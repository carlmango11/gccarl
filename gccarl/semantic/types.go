package semantic

import (
	"fmt"
	"strings"
)

type (
	VarName string
	VarID   int
)

type Var struct {
	ID    VarID
	Name  VarName
	Type  Type
	Const bool
}

func (v Var) String() string {
	return string(v.Name)
}

type TypeName string
type FuncName string

type PrimitiveType int

const (
	PrimUnset PrimitiveType = iota
	PrimInt32
	PrimUInt32
	PrimInt64
	PrimChar
	PrimBool
	PrimFloat32
)

func (p PrimitiveType) String() string {
	switch p {
	case PrimUnset:
		return "<no prim>"
	case PrimInt32:
		return "int32"
	case PrimUInt32:
		return "uint32"
	case PrimInt64:
		return "int64"
	case PrimChar:
		return "char"
	case PrimBool:
		return "bool"
	case PrimFloat32:
		return "float32"
	default:
		return fmt.Sprintf("<unknown prim type: %#x>", int(p))
	}
}

func (p PrimitiveType) Size() Size {
	switch p {
	case PrimInt32, PrimUInt32:
		return 4
	case PrimInt64:
		return 8
	case PrimChar:
		return 1
	case PrimBool:
		return 1
	}

	panic("unset primitive type")
}

var primRanking = []PrimitiveType{
	PrimBool, PrimChar, PrimInt32, PrimInt64, PrimUInt32,
}

var primRankingMap = map[PrimitiveType]int{}

func init() {
	for i, prim := range primRanking {
		primRankingMap[prim] = i
	}
}

func (p PrimitiveType) Higher(other PrimitiveType) bool {
	return primRankingMap[p] > primRankingMap[other]
}

func (p PrimitiveType) Signed() bool {
	switch p {
	case PrimUInt32:
		return false
	default:
		return true
	}
}

type Kind int

const (
	KindUnset Kind = iota
	KindVoid
	KindPrimitive
	KindStruct
	KindArray
	KindPointer
)

func (k Kind) String() string {
	switch k {
	case KindVoid:
		return "void"
	case KindPrimitive:
		return "primitive"
	case KindStruct:
		return "struct"
	case KindArray:
		return "array"
	case KindPointer:
		return "pointer"
	default:
		panic("unknown kind")
	}
}

type Size int

const (
	Size8  Size = 1
	Size32 Size = 4
	Size64 Size = 8
)

type StructType struct {
	Name   TypeName
	Fields []StructField
}

func (s StructType) Field(name FieldName) (StructField, bool) {
	for _, f := range s.Fields {
		if f.Name == name {
			return f, true
		}
	}

	return StructField{}, false
}

func (s StructType) FieldIndex(name FieldName) int {
	for i, f := range s.Fields {
		if f.Name == name {
			return i
		}
	}

	panic("did not find field")
}

type StructField struct {
	Name FieldName
	Type Type
}

type Type struct {
	Kind      Kind
	Prim      PrimitiveType
	SubType   *Type
	ArraySize int
	Struct    StructType
}

func (t Type) String() string {
	return fmt.Sprintf("[%v/%v]", t.Kind, t.Prim)
}

func (t Type) Size() Size {
	switch t.Kind {
	case KindPrimitive:
		return t.Prim.Size()
	case KindArray:
		return Size(t.ArraySize) * (*t.SubType).Size()
	case KindPointer:
		return 8
	case KindStruct:
		var s Size
		for _, f := range t.Struct.Fields {
			s += f.Type.Size()
		}
		return s
	}
	panic(fmt.Sprintf("unknown type %v", t))
}

func (t Type) Equals(t2 Type) bool {
	if t.Kind != t2.Kind {
		return false
	}

	if t.Prim != t2.Prim {
		return false
	}

	//if t.Struct != t2.Struct {
	//	return false
	//}

	if t.SubType == nil && t2.SubType == nil {
		return true
	}

	if t.SubType == nil || t2.SubType == nil {
		return false
	}

	if !t.SubType.Equals(*t2.SubType) {
		return false
	}

	return true
}

func (t Type) TakesInitList() bool {
	return t.Kind == KindArray || t.Kind == KindStruct
}

func (t Type) Indexable() bool {
	return t.Kind == KindArray || t.Kind == KindPointer
}

func (t Type) Field(i int) (Type, error) {
	switch t.Kind {
	case KindArray:
		return *t.SubType, nil
	case KindStruct:
		if i >= len(t.Struct.Fields) {
			return Type{}, fmt.Errorf("index out of bounds: %d", i)
		}

		return t.Struct.Fields[i].Type, nil
	}

	panic(fmt.Sprintf("%v does not have %v", t, i))
}

type Program struct {
	Strings  []string
	FuncDefs []*FuncDef
}

type FuncDef struct {
	ReturnType Type
	Name       FuncName
	Params     []Var
	Variadic   bool
	Statements []*Statement
}

type StructDef struct {
	Fields map[FieldName]Type
}

type Loop struct {
	Init      *Expr
	Condition *Expr
	Action    *Expr
	Body      *Statement
}

type Statement struct {
	DeclareInit *InitVar
	Expr        *Expr
	Return      *Expr
	Break       bool
	Continue    bool
	If          *If
	Loop        *Loop
	Compound    *Compound
	Switch      *Switch
}

type Switch struct {
	Check   *Expr
	Cases   []*SwitchCase
	Default []*Statement
}

type SwitchCase struct {
	Expr *Expr
	Body []*Statement
}

type Compound struct {
	Statements []*Statement
}

type If struct {
	Condition     *Expr
	Statement     *Statement
	ElseStatement *Statement
}

type StringID int

type CompareOp int

const (
	OpUnset CompareOp = iota
	OpEquals
	OpNotEquals
	OpLessThan
	OpLTE
	OpGTE
)

type NumericOp int

const (
	NumOpUnset NumericOp = iota
	NumOpAdd
	NumOpSub
	NumOpMultiply
	NumOpDivide
	NumOpMod
)

type CompareOpExpr struct {
	Left  *Expr
	Op    CompareOp
	Right *Expr
}

type NumericOpExpr struct {
	Left  *Expr
	Op    NumericOp
	Right *Expr
}

type ListEntry struct {
	Name []FieldName
	Init *Initialiser
}

type CompLiteral struct {
	Entries []*ListEntry
}

type InitList struct {
	Entries []*ListEntry
}

type FieldName string

type FieldExpr struct {
	Expr  *Expr
	Field FieldName
}

type IndexExpr struct {
	Expr  *Expr
	Index *Expr
}

type Expr struct {
	Type Type

	Assign      *Assign
	Compare     *CompareOpExpr
	Numeric     *NumericOpExpr
	FuncCall    *FuncCall
	Field       *FieldExpr
	Index       *IndexExpr
	Literal     *Literal
	AddressOf   *Expr
	Var         *Var
	Deref       *Expr
	Cast        *Cast
	CompLiteral *CompLiteral
	StringID    StringID
}

func (e *Expr) ConstantValue() int64 {
	switch {
	case e.Literal != nil:
		switch e.Type.Prim {
		case PrimInt32:
			return e.Literal.Int
		case PrimInt64:
			return e.Literal.Int
		case PrimChar:
			return int64(e.Literal.Char)
		default:
			panic("impl")
		}
	}

	panic("not constant")
}

func (e *Expr) String() string {
	var s strings.Builder

	switch {
	case e.Assign != nil:
		s.WriteString("assign")
	case e.Deref != nil:
		s.WriteString("*" + e.Deref.String())
	case e.Numeric != nil:
		s.WriteString("numeric")
	case e.FuncCall != nil:
		s.WriteString("funcCall")
	case e.Cast != nil:
		s.WriteString("cast")
	case e.Literal != nil:
		s.WriteString("literal")
	case e.Var != nil:
		s.WriteString(e.Var.String())
	case e.Index != nil:
		s.WriteString("index")
	case e.Field != nil:
		f := e.Field.Expr.String() + "."
		s.WriteString(fmt.Sprintf("%v%v", f, e.Field.Field))
	default:
		s.WriteString(fmt.Sprintf("unlisted %v", e.Type))
	}

	return s.String()
}

func (e *Expr) Writeable() bool {
	if e.Var != nil || e.Field != nil {
		return true
	}

	if e.Deref != nil {
		return e.Deref.Writeable()
	}

	return false
}

type IndexedVar struct {
	Name  Var
	Index int
}

type Cast struct {
	To   Type
	Expr *Expr
}

type Literal struct {
	Int  int64
	Char byte
}

type FuncCall struct {
	Func FuncName
	Args []*Expr
}

type Deref struct {
	Expr *Expr
}

type VarRead struct {
	Name  VarName
	Index []int
}

type Assign struct {
	To   *Expr
	Expr *Expr
}

type InitVar struct {
	Var         Var
	Initialiser *Initialiser
}

type Initialiser struct {
	Expr *Expr
	List *InitList
}
