package compiler

import (
	"github.com/carlmango11/gccarl/gccarl/semantic"
)

func (c *Compiler) compileFuncDef(f *semantic.FuncDef) (*Instrs, error) {
	c.locals = newStackVars()

	funcInstrs := &Instrs{}
	funcInstrs.addIndent()

	funcInstrs.addInstr("push rbp")
	funcInstrs.addInstr("mov rbp, rsp")

	body := &Instrs{}

	c.handleParamsDef(body, f.Params)

	for _, l := range f.Statements {
		err := c.compileStatement(body, l)
		if err != nil {
			return nil, err
		}
	}

	stackSize := c.locals.Size()
	if stackSize > 0 {
		funcInstrs.addInstr("sub rsp, %d", stackSize)
	}

	funcInstrs.instrs = append(funcInstrs.instrs, body.instrs...)

	funcInstrs.addInstr("mov rsp, rbp")
	funcInstrs.addInstr("pop rbp")
	funcInstrs.addInstr("ret")

	return funcInstrs, nil
}

func (c *Compiler) handleParamsDef(instrs *Instrs, ps []semantic.Var) {
	for i, p := range ps {
		instrs.addComment("receive %s", p.Name)

		offset := c.varOffset(p)
		instrs.movFromRegToOffset(p.Type.Size(), paramReg[i], offset) // todo no need
		c.registers.free(paramReg[i])
	}
}

func (c *Compiler) compileFunctionCall(instrs *Instrs, fc *semantic.FuncCall) (*Location, error) {
	paramLocs := make([]*Location, len(fc.Args))

	for i, expr := range fc.Args {
		loc, err := c.compileExpr(instrs, expr)
		if err != nil {
			return nil, err
		}

		paramLocs[i] = loc
	}

	for i, expr := range fc.Args {
		instrs.addComment("move arg %d for call to %s", i, fc.Func)

		if expr.Type.Kind == semantic.KindArray {
			instrs.addInstr("lea %s, [rbp-%d]", paramReg[i].Raw(8), paramLocs[i])
			continue
		}

		size := fc.Args[i].Type.Size()

		c.registers.reserve(instrs, paramReg[i])
		instrs.movLocToReg(size, paramLocs[i], paramReg[i])
	}

	instrs.addInstr("call %s", fc.Func)

	retType := c.funcs[fc.Func].ReturnType
	if retType.Kind == semantic.KindVoid {
		return nil, nil
	}

	return regLocation(RegA), nil
}

func regLocation(reg Register) *Location {
	return &Location{
		Type:     LTRegisterValue,
		Register: reg,
	}
}

func literalLoc(literal int64) *Location {
	return &Location{
		Type:    LTLiteral,
		Literal: literal,
	}
}
