package compiler

import (
	"fmt"
	"strings"

	"github.com/carlmango11/gccarl/gccarl/semantic"
)

type LocationType int

const (
	LTUnset LocationType = iota
	LTOffset
	LTRegisterValue
	LTLabel
	LTRegisterAddr
	LTLiteral
)

type Location struct {
	Type     LocationType
	Offset   Offset
	Register Register
	Label    DataLabel
	Literal  int64
}

// tells us whether this references a location in memory
func (l Location) IsMemory() bool {
	switch l.Type {
	case LTLabel, LTRegisterValue:
		return false
	default:
		return true
	}
}

type Instr struct {
	instr  string
	indent int
}

func (i Instr) String() string {
	return strings.Repeat("\t", i.indent) + i.instr
}

type DataLabel string

type FuncDef struct {
	ReturnType semantic.Type
	Params     []semantic.Var
}

type Compiler struct {
	funcs  map[semantic.FuncName]*FuncDef
	labelC int

	globals   map[semantic.VarID]Offset // TODO relative offset?
	locals    *StackVars
	registers *Registers
}

func New() *Compiler {
	return &Compiler{
		registers: newRegisters(),
		funcs: map[semantic.FuncName]*FuncDef{
			"assert": {
				ReturnType: semantic.Type{
					Kind: semantic.KindPrimitive,
					Prim: semantic.PrimInt64,
				},
			},
			"do_syscall": {
				ReturnType: semantic.Type{
					Kind: semantic.KindPrimitive,
					Prim: semantic.PrimInt64,
				},
			},
		},
	}
}

func (c *Compiler) Compile(prog *semantic.Program) ([]byte, error) {
	instrs, err := c.compile(prog)
	if err != nil {
		return nil, err
	}

	var output strings.Builder
	for _, instr := range instrs.instrs {
		output.WriteString(instr.String())
		output.WriteString("\n")
	}

	return []byte(output.String()), nil
}

func (c *Compiler) compile(prog *semantic.Program) (*Instrs, error) {
	full := &Instrs{}

	c.addDataSection(prog, full)

	full.addInstr("section .text")
	full.addInstr("global _start")

	full.addInstr("_start:")

	full.addInstr("\tcall main")
	full.addInstr("\thlt")

	addBuiltInRoutines(full)

	for _, fd := range prog.FuncDefs {
		c.funcs[fd.Name] = &FuncDef{
			ReturnType: fd.ReturnType,
			Params:     fd.Params,
		}
	}

	for _, fd := range prog.FuncDefs {
		funcInstrs, err := c.compileFuncDef(fd)
		if err != nil {
			return nil, err
		}

		full.addInstr("%s:", fd.Name)
		full.addInstrs(funcInstrs)
	}

	return full, nil
}

func addBuiltInRoutines(i *Instrs) {
	i.addInstr("assert:")

	i.addIndent()
	defer i.removeIndent()

	i.addInstr("push rbp")
	i.addInstr("mov rbp, rsp")
	i.addInstr("mov rax, 9")
	i.addInstr("syscall")
	i.addInstr("pop rbp")
	i.addInstr("ret")
}

func (c *Compiler) addDataSection(prog *semantic.Program, full *Instrs) {
	full.addInstr("section .data")

	for id, val := range prog.Strings {
		label := DataLabel(fmt.Sprintf("str_%d", id+1))
		full.addInstr(`%s db "%s", 0xA`, label, val)
	}
}

func (c *Compiler) compileStatement(instrs *Instrs, s *semantic.Statement) error {
	if s == nil {
		// TODO this is a bit of a cop-out but variable declarations generate a nil statement because there' nothing to
		// be done
		return nil
	}

	var loc Location
	var err error

	defer c.freeLocation(loc)

	switch {
	case s.Expr != nil:
		loc, err = c.compileExpr(instrs, s.Expr)
		return err
	case s.Return != nil:
		loc, err = c.compileExpr(instrs, s.Return)
		if err != nil {
			return err
		}

		c.registers.reserve(RegA) // kinda pointeless as I'll free it immediately?

		instrs.movLocToReg(s.Return.Type.Size(), loc, RegA)

		return nil
	case s.DeclareInit != nil:
		err := c.compileDecInit(instrs, s.DeclareInit)
		if err != nil {
			return err
		}

		return nil
	case s.If != nil:
		return c.compileIf(instrs, s.If)
	case s.Loop != nil:
		return c.compileLoop(instrs, s.Loop)
	case s.Switch != nil:
		return c.compileSwitch(instrs, s.Switch)
	case s.Compound != nil:
		for _, cs := range s.Compound.Statements {
			err := c.compileStatement(instrs, cs)
			if err != nil {
				return err
			}
		}

		return nil
	}

	panic("missing statement type")
}

func (c *Compiler) compileDecInit(instrs *Instrs, a *semantic.InitVar) error {
	instrs.addComment("START declare and assign %v", a.Var.Name)
	defer instrs.addComment("END declare and assign %v", a.Var.Name)

	toOffset := c.varOffset(a.Var)
	toLoc := offsetLoc(toOffset)

	switch {
	case a.Initialiser.List != nil:
		return c.compileInitialiser(instrs, a.Var.Type, toOffset, a.Initialiser)
	case a.Initialiser.Expr != nil:
		return c.compileExprCopyToLoc(instrs, toLoc, a.Initialiser.Expr)
	default:
		panic("invalid initialiser type")
	}
}

func (c *Compiler) compileInitialiser(instrs *Instrs, typ semantic.Type, to Offset, init *semantic.Initialiser) error {
	switch {
	case init.Expr != nil:
		loc, err := c.compileExpr(instrs, init.Expr)
		if err != nil {
			return err
		}

		return c.movExprToOffset(instrs, typ, loc, to)

	case init.List != nil:
		var i int

		for _, entry := range init.List.Entries {
			if len(entry.Name) > 0 {
				// jump to this
				i = fieldNameIndex(typ, entry.Name)
			}

			// get offset of i
			fieldOffset, fieldType := fieldByIndex(typ, i)
			i++

			err := c.compileInitialiser(instrs, fieldType, to-fieldOffset, entry.Init)
			if err != nil {
				return err
			}
		}

		return nil
	default:
		panic("invalid initialiser type")
	}
}

func fieldByIndex(typ semantic.Type, i int) (Offset, semantic.Type) {
	switch typ.Kind {
	case semantic.KindArray:
		return Offset(typ.SubType.Size()) * Offset(i), *typ.SubType
	case semantic.KindStruct:
		var offset Offset

		for j, f := range typ.Struct.Fields {
			if j == i {
				return offset, f.Type
			}

			offset += Offset(f.Type.Size())
		}

		panic("never reached i")
	}

	panic("invalid kind")
}

func fieldNameIndex(typ semantic.Type, names []semantic.FieldName) int {
	if len(names) > 1 {
		panic("impl")
	}

	for i, f := range typ.Struct.Fields {
		if f.Name == names[0] {
			return i
		}
	}

	panicf("field %s not found", names[0])
	return 0
}

func (c *Compiler) compileAssign(instrs *Instrs, to, e *semantic.Expr) (Location, error) {
	instrs.addComment("START assign: %v = %v", to, e)

	toLoc, err := c.compileExpr(instrs, to)
	if err != nil {
		return Location{}, err
	}

	defer c.freeLocation(toLoc)

	if toLoc.Type != LTOffset {
		panicf("cannot write to %v", toLoc.Type)
	}

	err = c.compileExprCopyToLoc(instrs, toLoc, e)
	if err != nil {
		return Location{}, err
	}

	return toLoc, nil
}

func (c *Compiler) compileExprCopyToLoc(instrs *Instrs, to Location, e *semantic.Expr) error {
	loc, err := c.compileExpr(instrs, e)
	if err != nil {
		return err
	}

	defer c.freeLocation(loc)

	c.movLocToLoc(instrs, e.Type.Size(), to, loc)

	return nil
}

func (c *Compiler) movLocToLoc(instrs *Instrs, s semantic.Size, to, from Location) {
	if !to.IsMemory() {
		panic("cannot assign to non-memory location")
	}

	switch from.Type {
	case LTRegisterValue:
		instrs.movFromReg(s, from.Register, to)
	case LTLiteral:
		instrs.movLiteral(s, from.Literal, to)
	case LTOffset, LTRegisterAddr:
		// memory to memory copy, need a middle man register
		copyReg := c.registers.allocate()
		defer c.registers.free(copyReg)

		instrs.movLocToLoc(s, copyReg, from, to)
	case LTLabel:
		panic("impl")
	default:
		panicf("invalid loc to loc mov: %v", from.Type)
	}
}

func (c *Compiler) compileExpr(instrs *Instrs, e *semantic.Expr) (Location, error) {
	instrs.addComment("COMPILE: %v", e.String())

	instrs.addIndent()
	defer instrs.removeIndent()

	switch {
	case e.Assign != nil:
		return c.compileAssign(instrs, e.Assign.To, e.Assign.Expr)
	case e.AddressOf != nil:
		return c.compileAddressOf(instrs, e.AddressOf)
	case e.Compare != nil:
		return c.compileCompare(instrs, e.Compare)
	case e.Numeric != nil:
		return c.compileNumeric(instrs, e.Numeric)
	case e.FuncCall != nil:
		return c.compileFunctionCall(instrs, e.FuncCall)
	case e.StringID != 0:
		return Location{
			Type:  LTLabel,
			Label: c.stringLabel(e.StringID),
		}, nil

	case e.Literal != nil:
		switch e.Type.Kind {
		case semantic.KindPrimitive:
			return literalLoc(*e.Literal), nil
		default:
			panic("invalid type")
		}
	case e.Deref != nil:
		return c.compileDeref(instrs, e.Deref)
	case e.Var != nil:
		return c.varExprLoc(*e.Var)
	case e.Field != nil:
		return c.compileFieldExpr(instrs, e.Field)
	case e.Index != nil:
		return c.compileIndexExpr(instrs, e.Index)
	case e.Cast != nil:
		return c.compileCast(instrs, e.Cast)
	}

	panic(fmt.Sprintf("unknown expr type: %+v", e))
}

func (c *Compiler) compileIndexExpr(instrs *Instrs, f *semantic.IndexExpr) (Location, error) {
	indexLoc, err := c.compileExpr(instrs, f.Index)
	if err != nil {
		return Location{}, err
	}

	c.registers.reserve(RegA)

	baseOffset := Offset(f.Expr.Type.SubType.Size())
	instrs.multiplyConstUnsigned(int64(baseOffset), indexLoc)

	indexMultipliedLoc := c.registers.unreserve(RegA)

	// result is in acc
	// TODO: optimisation here for indices known at compile time

	targetLoc, err := c.compileExpr(instrs, f.Expr)
	if err != nil {
		return Location{}, err
	}

	switch targetLoc.Type {
	case LTOffset:
		panic("need a new type of runtime offset?")
		instrs.sub(semantic.Size64, RegD, indexMultipliedLoc) // TODO completely wrong
		//targetLoc.Offset -= offset
	case LTRegisterValue:
		panic("cannot index into register")
	default:
		panic("invalid location")
	}

	return targetLoc, nil
}

func (c *Compiler) compileFieldExpr(instrs *Instrs, f *semantic.FieldExpr) (Location, error) {
	loc, err := c.compileExpr(instrs, f.Expr)
	if err != nil {
		return Location{}, err
	}

	offset := fieldNameOffset(f.Expr.Type, f.Field)

	switch loc.Type {
	case LTOffset:
		loc.Offset -= offset
	case LTRegisterAddr:
		instrs.addN(8, loc.Register, int(offset))
	default:
		panic("invalid location for field expr")
	}

	return loc, nil
}

func (c *Compiler) varOffset(v semantic.Var) Offset {
	// todo global

	return c.locals.Offset(v)
}

func (c *Compiler) varExprLoc(v semantic.Var) (Location, error) {
	offset := c.varOffset(v)

	return offsetLoc(offset), nil
}

func (c *Compiler) stringLabel(id semantic.StringID) DataLabel {
	return DataLabel(fmt.Sprintf("str_%d", id))
}

func (c *Compiler) compileIf(instrs *Instrs, ifs *semantic.If) error {
	loc, err := c.compileExpr(instrs, ifs.Condition)
	if err != nil {
		return err
	}

	instrs.movLocToReg(ifs.Condition.Type.Size(), loc, RegA)
	instrs.addInstr("mov %s, 1", RawRBX)

	instrs.addInstr("cmp %s, %s", RawRAX, RawRBX)

	endIfLabel := c.newLabel("end_if")
	elseLabel := c.newLabel("else")

	instrs.addInstr("jne %s", elseLabel)

	err = c.compileStatement(instrs, ifs.Statement)
	if err != nil {
		return err
	}

	// finished if clause, jump to end
	instrs.addInstr("jmp %s", endIfLabel)

	// else
	instrs.addInstr("%s:", elseLabel)

	err = c.compileStatement(instrs, ifs.ElseStatement)
	if err != nil {
		return err
	}

	instrs.addInstr("%v:", endIfLabel)

	return nil
}

func (c *Compiler) newLabel(prefix string) string {
	c.labelC++
	return fmt.Sprintf("%v_%d", prefix, c.labelC)
}

func (c *Compiler) compileCompare(instrs *Instrs, e *semantic.CompareOpExpr) (Location, error) {
	rightLoc, err := c.compileExpr(instrs, e.Right)
	if err != nil {
		return Location{}, err
	}

	instrs.movLocToReg(e.Left.Type.Size(), rightLoc, RegD)

	leftLoc, err := c.compileExpr(instrs, e.Left)
	if err != nil {
		return Location{}, err
	}

	r10 := RegR10.Raw(e.Left.Type.Size())
	instrs.addInstr("mov %s, 1", r10)

	instrs.cmp(e.Left.Type.Size(), RegD, leftLoc)

	jump := c.newLabel("jump")

	switch e.Op {
	case semantic.OpLessThan:
		instrs.addInstr("jl %s", jump)
	case semantic.OpEquals:
		instrs.addInstr("je %s", jump)
	case semantic.OpNotEquals:
		instrs.addInstr("jne %s", jump)
	case semantic.OpLTE:
		if e.Left.Type.Prim.Signed() {
			instrs.addInstr("jle %s", jump)
		} else {
			instrs.addInstr("jbe %s", jump)
		}
	case semantic.OpGTE:
		if e.Left.Type.Prim.Signed() {
			instrs.addInstr("jge %s", jump)
		} else {
			instrs.addInstr("jae %s", jump)
		}
	default:
		panic("missing op")
	}

	instrs.addInstr("mov %s, 0", r10)
	instrs.addInstr("%s:", jump)

	return Location{
		Type:     LTRegisterValue,
		Register: RegR10,
	}, nil
}

func (c *Compiler) movToStack(instrs *Instrs, s semantic.Size, from Location) Offset {
	switch from.Type {
	case LTOffset:
		return from.Offset
	case LTRegisterValue:
		offset := c.locals.Add(s)
		instrs.movFromRegToOffset(s, from.Register, offset)
		return offset
	default:
		panic("unknown location type")
	}
}

func (c *Compiler) compileNumeric(instrs *Instrs, n *semantic.NumericOpExpr) (Location, error) {
	rightLoc, err := c.compileExpr(instrs, n.Right)
	if err != nil {
		return Location{}, err
	}

	defer c.freeLocation(rightLoc)

	rightSize := n.Right.Type.Size()

	// check pointer arith
	if n.Left.Type.Kind == semantic.KindPointer {
		panic("impl reserve")
		instrs.movInt64ToReg(int64(n.Left.Type.SubType.Size()), RegDI)
		instrs.multiplySigned(n.Left.Type.Size(), RegDI, rightLoc)

		rightLoc = regLocation(RegDI)
		rightSize = semantic.Size64
	}

	//rightOffset := c.movToStack(instrs, rightSize, rightLoc) // TODO check this isn't needed
	//rightLoc = offsetLoc(rightOffset)

	leftLoc, err := c.compileExpr(instrs, n.Left)
	if err != nil {
		return Location{}, err
	}

	defer c.freeLocation(leftLoc)

	const leftReg = RegA
	c.registers.reserve(RegA)

	instrs.movLocToReg(rightSize, leftLoc, leftReg)

	// todo check right for pointer

	result := leftReg

	switch n.Op {
	case semantic.NumOpAdd:
		instrs.add(n.Left.Type.Size(), leftReg, rightLoc)
	case semantic.NumOpSub:
		instrs.sub(n.Left.Type.Size(), leftReg, rightLoc)
	case semantic.NumOpMultiply:
		// todo handle usigned
		instrs.multiplySigned(n.Left.Type.Size(), leftReg, rightLoc)
	case semantic.NumOpDivide, semantic.NumOpMod:
		c.registers.reserve(RegD) // need D for div instr
		defer c.registers.free(RegD)

		instrs.divideSigned(n.Left.Type.Size(), regLocation(leftReg), rightLoc) // todo: don't actually need to copy to reg for this

		if n.Op == semantic.NumOpMod {
			result = RegD
		} else {
			result = RegA
		}
	default:
		panic("missing op")
	}

	instrs.addComment("end numeric expr")

	return Location{
		Type:     LTRegisterValue,
		Register: result,
	}, nil
}

func (c *Compiler) compileLoop(instrs *Instrs, w *semantic.Loop) error {
	if w.Init != nil {
		_, err := c.compileExpr(instrs, w.Init)
		if err != nil {
			return err
		}
	}

	repeat := c.newLabel("repeat")
	instrs.addInstr("%v:", repeat)

	loc, err := c.compileExpr(instrs, w.Condition)
	if err != nil {
		return err
	}

	instrs.movLocToReg(w.Condition.Type.Size(), loc, RegA)
	instrs.addInstr("mov %s, 1", RawRBX)
	instrs.addInstr("cmp %s, %s", RawRAX, RawRBX)

	skip := c.newLabel("skip")
	instrs.addInstr("jne %s", skip)

	err = c.compileStatement(instrs, w.Body)
	if err != nil {
		return err
	}

	if w.Action != nil {
		instrs.addComment("finished body; do action")
		_, err = c.compileExpr(instrs, w.Action)
		if err != nil {
			return err
		}
	}

	instrs.addComment("start again")
	instrs.addInstr("jmp %s", repeat)

	instrs.addInstr("%v:", skip)
	return nil
}

func (c *Compiler) compileSwitch(instrs *Instrs, s *semantic.Switch) error {
	instrs.addComment("START switch")

	labels := make([]string, len(s.Cases))
	for i := range s.Cases {
		labels[i] = c.newLabel(fmt.Sprintf("case_%d", i))
	}

	// check
	checkLoc, err := c.compileExpr(instrs, s.Check)
	if err != nil {
		return err
	}

	instrs.movLocToReg(s.Check.Type.Size(), checkLoc, RegA)

	for i, sc := range s.Cases {
		val := sc.Expr.ConstantValue()

		//instrs.addInstr("mov %d, %s", RawRBX, val)
		instrs.addInstr("cmp %s, %d", RawRAX, val)
		instrs.addInstr("je %s", labels[i])
	}

	// cases:
	for i, sc := range s.Cases {
		instrs.addInstr("%s:", labels[i])

		for _, statement := range sc.Body {
			err := c.compileStatement(instrs, statement)
			if err != nil {
				return err
			}
		}
	}

	instrs.addComment("END switch")
	return nil
}

func (c *Compiler) compileAddressOf(instrs *Instrs, e *semantic.Expr) (Location, error) {
	loc, err := c.compileExpr(instrs, e)
	if err != nil {
		return Location{}, err
	}

	if loc.Type != LTOffset {
		return Location{}, fmt.Errorf("address of %s is not offset", loc.Type)
	}

	reg := c.registers.allocate()

	instrs.addInstr("lea %s, [rbp-%d] ; addressOf", reg.Raw(semantic.Size64), loc.Offset)

	//if addr.IsStack() {
	//	instrs.addInstr("lea %s, [rbp-%d] ; addressOf", RegA.Raw(typ.Size()), addr.stack)
	//} else {
	//	panic("impl")
	//	//instrs.addInstr("lea %s, [rel %s] ; addressOf", RegA.Raw(typ.Size()), addr.label)
	//}

	return Location{
		Type:     LTRegisterValue,
		Register: reg,
	}, nil
}

func (c *Compiler) compileDeref(instrs *Instrs, e *semantic.Expr) (Location, error) {
	if e.Type.Kind != semantic.KindPointer {
		return Location{}, fmt.Errorf("dereference of %s is not a pointer", e.Type)
	}

	loc, err := c.compileExpr(instrs, e)
	if err != nil {
		return Location{}, err
	}

	reg := c.registers.allocate()

	// loc contains the address of the thing to be deref'd
	instrs.movLocToReg(e.Type.Size(), loc, reg)

	return Location{
		Type:     LTRegisterAddr,
		Register: reg,
	}, nil
}

func (c *Compiler) movExprToOffset(instrs *Instrs, typ semantic.Type, loc Location, to Offset) error {
	switch loc.Type {
	case LTLiteral:
		instrs.movLiteral(typ.Size(), loc.Literal, offsetLoc(to))
		return nil
	case LTRegisterValue:
		instrs.movFromRegToOffset(typ.Size(), loc.Register, to)
		return nil
	case LTOffset:
		left := typ.Size()
		from := loc.Offset

		for left > 0 {
			thisMove := min(8, left)

			instrs.movOffsetToReg(thisMove, from, RegA)
			instrs.movFromRegToOffset(thisMove, RegA, to)

			from += Offset(thisMove)
			to += Offset(thisMove)
			left -= thisMove
		}

		return nil
	default:
		panic("invalid loc type")
	}
}

func (c *Compiler) compileCast(instrs *Instrs, cast *semantic.Cast) (Location, error) {
	loc, err := c.compileExpr(instrs, cast.Expr)
	if err != nil {
		return Location{}, err
	}

	if cast.To.Size() == cast.Expr.Type.Size() {
		// nothing to do
		return loc, nil
	}

	reg := c.registers.allocate()
	instrs.movLocToReg(cast.To.Size(), loc, reg)
	c.freeLocation(loc)

	return regLocation(reg), nil
}

func (c *Compiler) freeLocation(loc Location) {
	if loc.Type != LTRegisterValue && loc.Type != LTRegisterAddr {
		return
	}

	c.registers.free(loc.Register)
}

func typeInstrSize(s semantic.Size) string {
	switch s {
	case 1:
		return "byte"
	case 2:
		return "word"
	case 4:
		return "dword"
	case 8:
		return "qword"
	}

	panic("invalid")
}

func offsetLoc(o Offset) Location {
	return Location{
		Type:   LTOffset,
		Offset: o,
	}
}

func panicf(format string, args ...any) {
	panic(fmt.Sprintf(format, args...))
}
