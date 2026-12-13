package compiler

import "github.com/carlmango11/gccarl/gccarl/semantic"

type registerStatus int

const (
	RegStatusFree registerStatus = iota
	RegStatusUsed
	RegStatusReserved
)

type registerState struct {
	status registerStatus
	user   *Location
}

type Registers struct {
	reg map[Register]*registerState
}

func newRegisters() *Registers {
	states := make(map[Register]*registerState)
	for _, r := range allRegisters {
		states[r] = &registerState{}
	}

	return &Registers{
		reg: states,
	}
}

func (r *Registers) allocate() Register {
	for reg, state := range r.reg {
		if state.status != RegStatusFree {
			continue
		}

		r.reg[reg].status = RegStatusUsed
		return reg
	}

	panic("impl reg") // TODO duplication with try
}

func (r *Registers) tryAllocate() (Register, bool) {
	for reg, state := range r.reg {
		if state.status != RegStatusFree {
			continue
		}

		r.reg[reg].status = RegStatusUsed
		return reg, true
	}

	return RegUnset, false
}

func (r *Registers) reserve(instrs *Instrs, want Register) {
	state := r.reg[want]
	if state.status == RegStatusFree {
		state.status = RegStatusReserved
		return
	}

	// have to move it to another register or memory
	newReg, ok := r.tryAllocate()
	if ok {
		instrs.movFromReg(semantic.Size64, want, regLocation(newReg))
		r.reg[want].status = RegStatusReserved
		r.reg[newReg].user = r.reg[want].user
		r.reg[newReg].user.Register = newReg
		return
	}

	panic("move to memory")
}

func (r *Registers) free(x Register) {
	regState, ok := r.reg[x]
	if !ok {
		panic("register not found")
	}

	regState.status = RegStatusFree
	regState.user = nil
}

// demotes register from being reserved to just being in use and gives a tracking Location
func (r *Registers) unreserve(a Register) Location {
	newReg := r.allocate() // TODO use memory if none free

	r.reg[a].status = RegStatusUsed
	newLoc := regLocation(newReg)
	r.reg[a].user = &newLoc

	return newLoc
}
