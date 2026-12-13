package compiler

import (
	"log"
	"strings"

	"github.com/carlmango11/gccarl/gccarl/semantic"
)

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

func (r *Registers) allocate() *Location {
	loc, ok := r.tryAllocate()
	if ok {
		return loc
	}

	panic("impl reg")
}

func (r *Registers) tryAllocate() (*Location, bool) {
	for _, reg := range allRegisters { // use list to avoid randomness
		state := r.reg[reg]

		if state.status != RegStatusFree {
			continue
		}

		loc := regLocation(reg)
		r.reg[reg].status = RegStatusUsed
		r.reg[reg].user = loc

		log.Printf("allocated %v; %s", loc.Register, r.stateString())
		return loc, true
	}

	return nil, false
}

func (r *Registers) reserve(instrs *Instrs, want Register) {
	state := r.reg[want]
	if state.status == RegStatusReserved {
		panicf("attempted to double reserve %v", want)
	}

	if state.status == RegStatusFree {
		log.Printf("reserved %v; %v", want, r.stateString())
		state.status = RegStatusReserved
		return
	}

	// have to move it to another register or memory
	newLoc, ok := r.tryAllocate()
	if ok {
		instrs.movFromReg(semantic.Size64, want, newLoc)

		r.reg[want].status = RegStatusReserved

		newRegState := r.reg[newLoc.Register]
		newRegState.user = r.reg[want].user
		r.reg[want].user = nil

		newRegState.user.Register = newLoc.Register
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

	log.Printf("freed %v: %v", x, r.stateString())
}

// demotes register from being reserved to just being in use and gives a tracking Location
func (r *Registers) unreserve(a Register) *Location {
	// TODO use memory if none free
	r.reg[a].status = RegStatusUsed

	newLoc := regLocation(a)
	r.reg[a].user = newLoc

	log.Printf("unreserved %v, swapped to %v; %s", a, newLoc.Register, r.stateString())

	return newLoc
}

// demotes register from being reserved to just being in use and gives a tracking Location
func (r *Registers) unreserveAndFree(a Register) {
	newLoc := r.unreserve(a)
	r.free(newLoc.Register)
}

func (r *Registers) stateString() string {
	return "free: " + r.listStatus(RegStatusFree) + "  reserved: " + r.listStatus(RegStatusReserved) + " used: " + r.listStatus(RegStatusUsed)
}

func (r *Registers) listStatus(s registerStatus) string {
	var list []string
	for _, reg := range allRegisters {
		if r.reg[reg].status == s {
			list = append(list, string(reg))
		}
	}

	return "[" + strings.Join(list, ", ") + "]"
}
