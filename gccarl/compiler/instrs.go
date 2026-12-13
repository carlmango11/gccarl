package compiler

import (
	"fmt"
	"strconv"

	"github.com/carlmango11/gccarl/gccarl/semantic"
)

type Instrs struct {
	instrs []Instr
	indent int
}

func (i *Instrs) addInstr(format string, args ...any) {
	instr := fmt.Sprintf(format, args...)
	i.instrs = append(i.instrs, Instr{instr, i.indent})
}

func (i *Instrs) addInstrs(inner *Instrs) {
	for _, instr := range inner.instrs {
		i.instrs = append(i.instrs, instr)
	}
}

func (i *Instrs) movInt64ToReg(n int64, to Register) {
	i.addInstr("mov %s, %d", to.Raw(8), n)
}

func (i *Instrs) movInt32ToReg(n int32, to Register) {
	i.addInstr("mov %s, %d", to.Raw(4), n)
}

func (i *Instrs) movByteToReg(b byte, to Register) {
	i.addInstr("mov %s, 0x%X", to.Raw(1), b)
}

func (i *Instrs) movOffsetToReg(s semantic.Size, from Offset, to Register) {
	i.addInstr("mov %s, %s", to.Raw(s), offsetOperand(s, from))
}

func (i *Instrs) movLocToReg(s semantic.Size, from *Location, to Register) {
	i.addInstr("mov %s, %s", to.Raw(s), locOperand(s, from))
}

func (i *Instrs) lea(from *Location, to Register) {
	i.addInstr("lea %s, %s", regOperand(semantic.Size64, to), locOperand(semantic.Size64, from))
}

func (i *Instrs) movFromRegToOffset(s semantic.Size, from Register, to Offset) {
	i.addInstr("mov %s, %s", offsetOperand(s, to), from.Raw(s))
}

func (i *Instrs) movFromReg(s semantic.Size, from Register, to *Location) {
	i.addInstr("mov %s, %s", locOperand(s, to), from.Raw(s))
}

func (i *Instrs) movLiteral(s semantic.Size, lit int64, to *Location) {
	i.addInstr("mov %s, %d", locOperand(s, to), lit)
}

func (i *Instrs) cmp(s semantic.Size, reg Register, l2 *Location) {
	i.addInstr("cmp %s, %s", reg.Raw(s), locOperand(s, l2))
}

func (i *Instrs) addComment(format string, args ...any) {
	i.addInstr("; "+format, args...)
}

func (i *Instrs) sub(s semantic.Size, reg Register, l2 *Location) {
	i.addInstr("sub %s, %s", reg.Raw(s), locOperand(s, l2))
}

func (i *Instrs) multiplySigned(s semantic.Size, reg Register, l2 *Location) {
	i.addInstr("imul %s, %s", reg.Raw(s), locOperand(s, l2))
}

func (i *Instrs) multiplyConstUnsigned(c int64, l2 *Location) {
	i.movInt64ToReg(c, RegA)
	i.addInstr("mul %s", locOperand(semantic.Size8, l2))
}

// res = RAX; remainder: RDX
func (i *Instrs) divideSigned(s semantic.Size, numerator *Location, denom *Location) {
	i.movLocToReg(s, denom, RegB) // save this

	i.movLocToReg(s, numerator, RegA)

	switch s {
	case semantic.Size32:
		i.addInstr("cdq")
	case semantic.Size64:
		i.addInstr("cqo")
	default:
		panic("impl")
	}

	i.movLocToReg(s, regLocation(RegB), RegDI) // TODO can't assume this is free
	i.addInstr("idiv %s", RegDI.Raw(s))
}

func (i *Instrs) add(s semantic.Size, reg Register, l2 *Location) {
	i.addInstr("add %s, %s", reg.Raw(s), locOperand(s, l2))
}

func (i *Instrs) addN(s semantic.Size, reg Register, n int) {
	i.addInstr("add %s, %d", reg.Raw(s), n)
}

func (i *Instrs) movLocToLoc(size semantic.Size, copyReg Register, from, to *Location) {
	remain := size

	for remain > 0 {
		m := min(8, remain) // either whatever's left or the full 64 bits

		i.movLocToReg(m, from, copyReg)
		i.movFromReg(m, copyReg, to)

		remain -= m

		from = i.advanceLocation(size, from, m)
		to = i.advanceLocation(size, to, m)
	}
}

func (i *Instrs) advanceLocation(size semantic.Size, l *Location, advanceBy semantic.Size) *Location {
	switch l.Type {
	case LTRegisterAddr:
		i.addN(semantic.Size64, l.Register, int(advanceBy))
	case LTOffset:
		l.Offset += Offset(size)
	default:
		panic("invalid advance loc")
	}

	return l
}

func (i *Instrs) addIndent() {
	i.indent++
}

func (i *Instrs) removeIndent() {
	i.indent--
}

func offsetOperand(s semantic.Size, o Offset) string {
	return fmt.Sprintf("%s [rbp-%d]", typeInstrSize(s), o)
}

func addrOperand(s semantic.Size, r Register) string {
	return fmt.Sprintf("%s [%s]", typeInstrSize(s), string(r.Raw(semantic.Size64)))
}

func labelOperand(l DataLabel) string {
	return fmt.Sprintf("%s [rel %s]", typeInstrSize(8), string(l))
}

func regOperand(s semantic.Size, r Register) string {
	return string(r.Raw(s))
}

func locOperand(s semantic.Size, l *Location) string {
	switch l.Type {
	case LTRegisterValue:
		if l.Register == RegUnset {
			panic("unset register in location")
		}

		return regOperand(s, l.Register)
	case LTOffset:
		return offsetOperand(s, l.Offset)
	case LTRegisterAddr:
		return addrOperand(s, l.Register)
	case LTLabel:
		return labelOperand(l.Label)
	case LTLiteral:
		return strconv.FormatInt(l.Literal, 10)
	}

	panic("invalid loc operand type")
}
