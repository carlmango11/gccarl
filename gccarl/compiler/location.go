package compiler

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
func (l *Location) IsMemory() bool {
	switch l.Type {
	case LTLabel, LTRegisterValue:
		return false
	default:
		return true
	}
}

func offsetLoc(o Offset) *Location {
	return &Location{
		Type:   LTOffset,
		Offset: o,
	}
}
func regLocation(reg Register) *Location {
	return &Location{
		Type:     LTRegisterValue,
		Register: reg,
	}
}

func addrLocation(register Register) *Location {
	return &Location{
		Type:     LTRegisterAddr,
		Register: register,
	}
}

func literalLoc(literal int64) *Location {
	return &Location{
		Type:    LTLiteral,
		Literal: literal,
	}
}
