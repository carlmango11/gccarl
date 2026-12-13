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
	RegR8    Register = "r8"
	RegR9    Register = "r9"
	RegR10   Register = "r10"
	RegR11   Register = "r11"
	RegR12   Register = "r12"
	RegR13   Register = "r13"
	RegR14   Register = "r14"
	RegR15   Register = "r15"
)

var allRegisters = []Register{
	RegA,
	RegB,
	RegD,
	RegDI,
	RegSI,
	RegR8,
	RegR9,
	RegR10,
	RegR11,
	RegR12,
	RegR13,
	RegR14,
	RegR15,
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
	RawR8D   RawReg = "r8d"
	RawR9D   RawReg = "r9d"
	RawR10D  RawReg = "r10d"
	RawR11D  RawReg = "r11d"
	RawR12D  RawReg = "r12d"
	RawR13D  RawReg = "r13d"
	RawR14D  RawReg = "r14d"
	RawR15D  RawReg = "r15d"

	RawRAX RawReg = "rax"
	RawRBX RawReg = "rbx"
	RawRDI RawReg = "rdi"
	RawRSI RawReg = "rsi"
	RawRDX RawReg = "rdx"
	RawR8  RawReg = "r8"
	RawR9  RawReg = "r9"
	RawR10 RawReg = "r10"
	RawR11 RawReg = "r11"
	RawR12 RawReg = "r12"
	RawR13 RawReg = "r13"
	RawR14 RawReg = "r14"
	RawR15 RawReg = "r15"

	RawAL   RawReg = "al"
	RawBL   RawReg = "bl"
	RawDIL  RawReg = "dil"
	RawSIL  RawReg = "sil"
	RawDL   RawReg = "dl"
	RawR8B  RawReg = "r8b"
	RawR9B  RawReg = "r9b"
	RawR10B RawReg = "r10b"
	RawR11B RawReg = "r11b"
	RawR12B RawReg = "r12b"
	RawR13B RawReg = "r13b"
	RawR14B RawReg = "r14b"
	RawR15B RawReg = "r15b"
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
	RegR8: {
		1: RawR8B,
		4: RawR8D,
		8: RawR8,
	},
	RegR9: {
		1: RawR9B,
		4: RawR9D,
		8: RawR9,
	},
	RegR10: {
		1: RawR10B,
		4: RawR10D,
		8: RawR10,
	},
	RegR11: {
		1: RawR11B,
		4: RawR11D,
		8: RawR11,
	},
	RegR12: {
		1: RawR12B,
		4: RawR12D,
		8: RawR12,
	},
	RegR13: {
		1: RawR13B,
		4: RawR13D,
		8: RawR13,
	},
	RegR14: {
		1: RawR14B,
		4: RawR14D,
		8: RawR14,
	},
	RegR15: {
		1: RawR15B,
		4: RawR15D,
		8: RawR15,
	},
}
