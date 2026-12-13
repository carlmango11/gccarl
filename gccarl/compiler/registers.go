package compiler

import (
	"fmt"

	"github.com/carlmango11/gccarl/gccarl/semantic"
)

type Register string

const (
	RegUnset Register = "unset"
	RegA     Register = "a"
	RegB     Register = "b"
	RegD     Register = "d"
	RegDI    Register = "di"
	RegSI    Register = "si"
	RegR10   Register = "r10"
)

var allRegisters = []Register{
	RegA,
	RegB,
	RegD,
	RegDI,
	RegSI,
	RegR10,
}

func (r Register) Raw(s semantic.Size) RawReg {
	raw, ok := sizedReg[r][s]
	if !ok {
		panic(fmt.Sprintf("unknown register type: %v %v", r, s))
	}

	return raw
}

type RawReg string

const (
	RawUnset RawReg = ""
	RawEAX   RawReg = "eax"
	RawEBX   RawReg = "ebx"
	RawEDI   RawReg = "edi"
	RawESI   RawReg = "esi"
	RawEDX   RawReg = "edx"
	RawR10D  RawReg = "r10d"

	RawRAX RawReg = "rax"
	RawRBX RawReg = "rbx"
	RawRDI RawReg = "rdi"
	RawRSI RawReg = "rsi"
	RawRDX RawReg = "rdx"
	RawR10 RawReg = "r10"

	RawAL   RawReg = "al"
	RawBL   RawReg = "bl"
	RawDIL  RawReg = "dil"
	RawSIL  RawReg = "sil"
	RawDL   RawReg = "dl"
	RawR10B RawReg = "r10b"
)

var paramReg = []Register{
	RegDI, RegSI, RegD, RegR10,
}

var sizedReg = map[Register]map[semantic.Size]RawReg{
	RegA: {
		1: RawAL,
		4: RawEAX,
		8: RawRAX,
	},
	RegB: {
		1: RawBL,
		4: RawEBX,
		8: RawRBX,
	},
	RegR10: {
		1: RawR10B,
		4: RawR10D,
		8: RawR10,
	},
	RegD: {
		1: RawDL,
		4: RawEDX,
		8: RawRDX,
	},
	RegDI: {
		1: RawDIL,
		4: RawEDI,
		8: RawRDI,
	},
	RegSI: {
		1: RawSIL,
		4: RawESI,
		8: RawRSI,
	},
}
