package semantic

import (
	"fmt"
	"strconv"

	"github.com/carlmango11/gccarl/gccarl/generated/cparser"
)

type builder struct {
	funcs     map[cparser.IDEN]Type
	strs      []string
	scopes    []*Scope
	nextVarID VarID
}

type Scope struct {
	vars    map[cparser.IDEN]Var
	structs map[cparser.IDEN]Type
	types   map[cparser.IDEN]Type
}

var compareOp = map[cparser.OperatorType]CompareOp{
	cparser.OperatorTypeLess:     OpLessThan,
	cparser.OperatorTypeEqual:    OpEquals,
	cparser.OperatorTypeNotEqual: OpNotEquals,
	cparser.OperatorTypeLte:      OpLTE,
	cparser.OperatorTypeGte:      OpGTE,
}

var numericalOps = map[cparser.OperatorType]NumericOp{
	cparser.OperatorTypePlus:     NumOpAdd,
	cparser.OperatorTypeMultiply: NumOpMultiply,
	cparser.OperatorTypeDivide:   NumOpDivide,
	cparser.OperatorTypeMod:      NumOpMod,
	cparser.OperatorTypeMinus:    NumOpSub, // todo inconsistent naming
}

func Build(program *cparser.Main) (*Program, error) {
	b := &builder{
		funcs: map[cparser.IDEN]Type{
			"do_syscall": {
				Kind: KindVoid,
			},
			"assert": {
				Kind: KindVoid,
			},
		},
		scopes: []*Scope{newScope()},
	}

	b.funcs["print"] = Type{
		Kind: KindVoid,
	}

	return b.build(program)
}

func (b *builder) build(p *cparser.Main) (*Program, error) {
	var funcDecs []*FuncDef

	for _, dd := range p.Main.DecDef {
		switch dd.Type {
		case cparser.DecDefTypeFuncDef:
			f, err := b.toFuncDef(dd.FuncDef)
			if err != nil {
				return nil, err
			}

			funcDecs = append(funcDecs, f)
		case cparser.DecDefTypeDeclaration:
			err := b.processDeclaration(dd.Declaration.Declaration)
			if err != nil {
				return nil, err
			}
		}
	}

	return &Program{
		FuncDefs: funcDecs,
		Strings:  b.strs,
	}, nil
}

func (b *builder) newScope() {
	b.scopes = append(b.scopes, newScope())
}

func (b *builder) dropScope() {
	b.scopes = b.scopes[:len(b.scopes)-1]
}

func (b *builder) toFuncDef(f *cparser.DecDef_FuncDefOption) (*FuncDef, error) {
	b.newScope()
	defer b.dropScope()

	returnType, err := b.toReturnType(f.Type)
	if err != nil {
		return nil, err
	}

	b.funcs[f.IDEN] = returnType

	var paramVars []Var
	var variadic bool

	if f.ParamsDef != nil && f.ParamsDef.Type != cparser.ParamsDefTypeVoid {
		ps := []*cparser.ParamDef{f.ParamsDef.Params.ParamDef}
		for _, x := range f.ParamsDef.Params.CommaParamDef {
			ps = append(ps, x.Param.ParamDef)
		}

		for _, astParam := range ps {
			switch astParam.Type {
			case cparser.ParamDefTypeParam:
				v, err := b.declareVar(astParam.Param.Type, astParam.Param.VariableDef, true)
				if err != nil {
					return nil, err
				}

				paramVars = append(paramVars, v)

			case cparser.ParamDefTypeVariadic:
				variadic = true // TODO check it's last
			}
		}
	}

	var statements []*Statement
	for _, s := range f.Block.Block.StatementDeclaration {
		switch s.Type {
		case cparser.StatementDeclarationTypeS:
			statement, err := b.toStatement(s.S.Statement)
			if err != nil {
				return nil, err
			}

			statements = append(statements, statement)
		case cparser.StatementDeclarationTypeD:
			err := b.processDeclaration(s.D.Declaration)
			if err != nil {
				return nil, err
			}
		}
	}

	return &FuncDef{
		ReturnType: returnType,
		Name:       FuncName(f.IDEN),
		Params:     paramVars,
		Variadic:   variadic,
		Statements: statements,
	}, nil
}

func (b *builder) declareVar(astType *cparser.Type, v *cparser.VariableDef, isParam bool) (Var, error) {
	raw, err := b.varDefToRaw(astType, v)
	if err != nil {
		return Var{}, err
	}

	typ, err := b.toType(raw, isParam)
	if err != nil {
		return Var{}, err
	}

	varName := varDefName(v)

	_, ok := b.scope().vars[varName]
	if ok {
		return Var{}, fmt.Errorf("variable %s already declared", varName)
	}

	newVar := b.newVar(varName, typ, false) // TODO; handle const

	b.scope().vars[varName] = newVar

	return newVar, nil
}

func varDefName(v *cparser.VariableDef) cparser.IDEN {
	switch v.Type {
	case cparser.VariableDefTypePointer:
		p := v.Pointer.VariableDef
		for {
			if p.Type == cparser.VariableDefTypeVariable {
				return p.Variable.IDEN
			}

			p = p.Pointer.VariableDef
		}
	case cparser.VariableDefTypeVariable:
		return v.Variable.IDEN
	default:
		panic(fmt.Sprintf("unhandled variable type %s", v.Type))
	}
}

func (b *builder) getVar(n cparser.IDEN) (Var, error) {
	for i := len(b.scopes) - 1; i >= 0; i-- {
		s, ok := b.scopes[i].vars[n]
		if ok {
			return s, nil
		}
	}

	return Var{}, fmt.Errorf("variable %s not declared", n)
}

func (b *builder) scope() *Scope {
	return b.scopes[len(b.scopes)-1]
}

func panicf(format string, args ...any) {
	panic(fmt.Sprintf(format, args...))
}

func astTypeToPrim(typ *cparser.Type) PrimitiveType {
	switch typ.Type {
	case cparser.TypeTypeInt:
		return PrimInt32
	case cparser.TypeTypeChar:
		return PrimChar
	case cparser.TypeTypeUnsignedInt:
		return PrimUInt32
	case cparser.TypeTypeLong:
		return PrimInt64
	case cparser.TypeTypeConst:
		return astTypeToPrim(typ.Const.Type)
	default:
		// custom
		panic("impl")
	}
}

func (b *builder) toReturnType(i *cparser.Type) (Type, error) {
	kind := KindPrimitive

	var prim PrimitiveType
	switch i.Type {
	case cparser.TypeTypeInt:
		prim = PrimInt32
	case cparser.TypeTypeChar:
		prim = PrimChar
	case cparser.TypeTypeVoid:
		return Type{
			Kind: KindVoid,
		}, nil
	default:
		// custom
		panic("impl")
	}

	return Type{
		Kind: kind,
		Prim: prim,
	}, nil
}

func (b *builder) toStatement(s *cparser.Statement) (*Statement, error) {
	switch s.Type {
	case cparser.StatementTypeSwitch:
		sw, err := b.toSwitch(s.Switch)
		if err != nil {
			return nil, err
		}

		return &Statement{
			Switch: sw,
		}, nil
	case cparser.StatementTypeIf:
		ifC, err := b.toIf(s.If)
		if err != nil {
			return nil, err
		}

		return &Statement{
			If: ifC,
		}, nil
	case cparser.StatementTypeWhile:
		w, err := b.fromWhile(s.While)
		if err != nil {
			return nil, err
		}

		return &Statement{
			Loop: w,
		}, nil
	case cparser.StatementTypeFor:
		f, err := b.toFor(s.For)
		if err != nil {
			return nil, err
		}

		return &Statement{
			Loop: f,
		}, nil
	case cparser.StatementTypeDecAssign:
		a, err := b.toDecAssign(s.DecAssign.DecAssign.Standard)
		if err != nil {
			return nil, err
		}

		return &Statement{
			DeclareInit: a,
		}, nil
	case cparser.StatementTypeBreak:
		return &Statement{
			Break: true,
		}, nil
	case cparser.StatementTypeContinue:
		return &Statement{
			Continue: true,
		}, nil
	case cparser.StatementTypeReturn:
		var expr *Expr

		if s.Return.Expr != nil {
			var err error
			expr, err = b.toExpr(s.Return.Expr)
			if err != nil {
				return nil, err
			}
		}

		return &Statement{
			Return: &Return{
				Expr: expr,
			},
		}, nil
	case cparser.StatementTypeExpr:
		expr, err := b.toExpr(s.Expr.Expr)
		if err != nil {
			return nil, err
		}

		return &Statement{
			Expr: expr,
		}, nil
	case cparser.StatementTypeCompound:
		c, err := b.toCompoundStatement(s.Compound)
		if err != nil {
			return nil, err
		}

		return &Statement{
			Compound: c,
		}, nil
	}

	panic("invalid statement: " + s.Type)
}

func (b *builder) toCompoundStatement(s *cparser.Statement_CompoundOption) (*Compound, error) {
	b.newScope()
	defer b.dropScope()

	var statements []*Statement

	for _, sNode := range s.Block.Block.StatementDeclaration {
		switch sNode.Type {
		case cparser.StatementDeclarationTypeS:
			compoundS, err := b.toStatement(sNode.S.Statement)
			if err != nil {
				return nil, err
			}

			statements = append(statements, compoundS)
		case cparser.StatementDeclarationTypeD:
			panic("impl")
		}
	}

	return &Compound{
		Statements: statements,
	}, nil
}

func (b *builder) toDecAssign(a *cparser.DecAssign_StandardOption) (*InitVar, error) {
	v, err := b.declareVar(a.Type, a.VariableDef, false)
	if err != nil {
		return nil, err
	}

	init, err := b.toInitialiser(v.Type, a.Initialiser)
	if err != nil {
		return nil, err
	}

	return &InitVar{
		Var:         v,
		Initialiser: init,
	}, nil
}

func (b *builder) toExpr(expr *cparser.Expr) (*Expr, error) {
	switch expr.Type {
	case cparser.ExprTypeComp:
		return b.fromCompoundExpr(expr.Comp)
	case cparser.ExprTypeSubExpr:
		return b.fromSubExpr(expr.SubExpr.SubExpr)
	}

	panic("invalid expression: " + string(expr.Type))
}

func (b *builder) fromSubExpr(sub *cparser.SubExpr) (*Expr, error) {
	switch sub.Type {
	case cparser.SubExprTypeSizeof:
		return b.toSizeOf(sub.Sizeof.SizeofArgs)
	case cparser.SubExprTypeFuncCall:
		fc, err := b.toFuncCall(sub.FuncCall)
		if err != nil {
			return nil, err
		}

		returnType, ok := b.funcs[sub.FuncCall.IDEN]
		if !ok {
			return nil, fmt.Errorf("function %s not declared", sub.FuncCall.IDEN)
		}

		return &Expr{
			Type:     returnType,
			FuncCall: fc,
		}, nil
	case cparser.SubExprTypeAddressOf:
		expr, err := b.fromSubExpr(sub.AddressOf.SubExpr)
		if err != nil {
			return nil, err
		}

		if !expr.Writeable() {
			return nil, fmt.Errorf("cannot assign to expression %v", expr)
		}

		return &Expr{
			Type: Type{
				Kind:    KindPointer,
				SubType: &expr.Type,
			},
			AddressOf: expr,
		}, nil
	case cparser.SubExprTypeDeref:
		expr, err := b.fromSubExpr(sub.Deref.SubExpr)
		if err != nil {
			return nil, err
		}

		return &Expr{
			Type:  *expr.Type.SubType,
			Deref: expr,
		}, nil
	case cparser.SubExprTypeVariable:
		return b.fromVarOption(sub.Variable)
	case cparser.SubExprTypeValue:
		v := sub.Value

		switch v.Value.Type {
		case cparser.ValueTypeStr:
			s := string(v.Value.Str.STR)
			b.strs = append(b.strs, s[1:len(s)-1])

			return &Expr{
				Type: Type{
					Kind: KindArray,
					SubType: &Type{
						Kind: KindPrimitive,
						Prim: PrimChar,
					},
					ArraySize: len(s),
				},
				StringID: StringID(len(b.strs)),
			}, nil
		case cparser.ValueTypeInt:
			i, err := strconv.ParseInt(string(v.Value.Int.NUM), 10, 64)
			if err != nil {
				return nil, err
			}

			return &Expr{
				Type:    int64Type(),
				Literal: &i,
			}, nil
		case cparser.ValueTypeChar:
			chStr := v.Value.Char.CHAR[1 : len(v.Value.Char.CHAR)-1]

			if len(chStr) == 0 {
				return nil, fmt.Errorf("empty char")
			}

			if len(chStr) > 2 {
				return nil, fmt.Errorf("char too long")
			}

			intVal := int64(chStr[0])

			if len(chStr) == 1 {
				return &Expr{
					Type:    charType(),
					Literal: &intVal,
				}, nil
			}

			// escaped
			if chStr[0:1] != `\` {
				return nil, fmt.Errorf("expected \\ in char %s", chStr)
			}

			// \0 is a null character which should just be 0
			var charByte byte
			if chStr != `\0` {
				unquoted, err := strconv.Unquote(`"` + string(chStr) + `"`)
				if err != nil {
					return nil, fmt.Errorf("error unquoting: %w", err)
				}

				charByte = unquoted[0]
			}

			intVal = int64(charByte)

			return &Expr{
				Type:    charType(),
				Literal: &intVal,
			}, nil
		default:
			panic("invalid value expression: " + string(v.Value.Type))
		}
	case cparser.SubExprTypeParens:
		e, err := b.toExpr(sub.Parens.Expr)
		if err != nil {
			return nil, err
		}

		return e, nil
	case cparser.SubExprTypeCast:
		raw, err := b.paramTypeToRaw(sub.Cast.ParameterisedType.TypeArg.Type, sub.Cast.ParameterisedType.TypeArg.TypeArgs)
		if err != nil {
			return nil, err
		}

		typ, err := b.toType(raw, false)
		if err != nil {
			return nil, err
		}

		e, err := b.fromSubExpr(sub.Cast.SubExpr)
		if err != nil {
			return nil, err
		}

		return &Expr{
			Type: typ,
			Cast: &Cast{
				To:   typ,
				Expr: e,
			},
		}, nil
	}

	panic("invalid sub expression: " + string(sub.Type))
}

func (b *builder) fromVarOption(vo *cparser.SubExpr_VariableOption) (*Expr, error) {
	v, err := b.getVar(vo.SubVariableAccess.V.IDEN)
	if err != nil {
		return nil, err
	}

	e := &Expr{
		Type: v.Type,
		Var:  &v,
	}

	// array indexing
	e, err = b.wrapArrayIndexing(e, string(vo.SubVariableAccess.V.IDEN), vo.SubVariableAccess.V.ArrayIndexAccess)
	if err != nil {
		return nil, err
	}

	return b.fromVarOptionRecursive(e, string(vo.SubVariableAccess.V.IDEN), vo.InnerSubVariableAccess)
}

func (b *builder) fromVarOptionRecursive(inner *Expr, parentName string, sub []*cparser.InnerSubVariableAccess) (*Expr, error) {
	if len(sub) == 0 {
		return inner, nil
	}

	x := sub[0]
	rest := sub[1:]

	var structType Type
	var subVar *cparser.SubVariableAccess

	switch x.Type {
	case cparser.InnerSubVariableAccessTypeDot:
		if inner.Type.Kind != KindStruct {
			return nil, fmt.Errorf("%v is not a struct", parentName)
		}

		structType = inner.Type
		subVar = x.Dot.SubVariableAccess

	case cparser.InnerSubVariableAccessTypeArrow:
		if inner.Type.Kind != KindPointer {
			return nil, fmt.Errorf("cannot use %v->%v for non-pointer", parentName, x.Arrow.SubVariableAccess.V.IDEN)
		}

		structType = *inner.Type.SubType
		subVar = x.Arrow.SubVariableAccess

		inner = &Expr{
			Type:  *inner.Type.SubType,
			Deref: inner,
		}

	default:
		panic("invalid sub expression: " + string(x.Type))
	}

	if structType.Kind != KindStruct {
		return nil, fmt.Errorf("%v is not a struct", parentName)
	}

	f, ok := structType.Struct.Field(FieldName(subVar.V.IDEN))
	if !ok {
		return nil, fmt.Errorf("%v does not have field %v", parentName, subVar.V.IDEN)
	}

	inner = &Expr{
		Type: f.Type,
		Field: &FieldExpr{
			Expr:  inner,
			Field: f.Name,
		},
	}

	// array indexing
	var err error
	inner, err = b.wrapArrayIndexing(inner, string(f.Name), subVar.V.ArrayIndexAccess)
	if err != nil {
		return nil, err
	}

	return b.fromVarOptionRecursive(inner, string(f.Name), rest)
}

func (b *builder) wrapArrayIndexing(inner *Expr, parentName string, arr []*cparser.ArrayIndexAccess) (*Expr, error) {
	if len(arr) == 0 {
		return inner, nil
	}

	x := arr[0]
	rest := arr[1:]

	if !inner.Type.Indexable() {
		return nil, fmt.Errorf("%v is not indexable", parentName)
	}

	idx, err := b.toExpr(x.ArrayIndex.Expr)
	if err != nil {
		return nil, fmt.Errorf("invalid array index expr %v: %v", x.ArrayIndex.Expr, err)
	}

	inner = &Expr{
		Type: *inner.Type.SubType,
		Index: &IndexExpr{
			Expr:  inner,
			Index: idx,
		},
	}

	return b.wrapArrayIndexing(inner, "fix me", rest) // todo fix parent
}

func (b *builder) toArrayLit(av *cparser.ArrayEntries_EntriesOption) ([]*Expr, error) {
	exprsNodes := []*cparser.Expr{av.Expr}
	for _, e := range av.CommaExpr {
		exprsNodes = append(exprsNodes, e.CommaExpr.Expr)
	}

	var exprs []*Expr

	for _, astExpr := range exprsNodes {
		expr, err := b.toExpr(astExpr)
		if err != nil {
			return nil, err
		}

		// type check TODO

		exprs = append(exprs, expr)
	}

	return exprs, nil
}

func (b *builder) toInitList(typ Type, e *cparser.CompEntries) (*InitList, error) {
	if !typ.TakesInitList() {
		return nil, fmt.Errorf("%v cannot take an initialiser list", typ)
	}

	exprsNodes := []*cparser.CompEntry{e.Entries.CompEntry}
	for _, e := range e.Entries.CommaCompEntry {
		exprsNodes = append(exprsNodes, e.E.CompEntry)
	}

	var entries []*ListEntry

	var i int

	for _, node := range exprsNodes {
		var names []FieldName
		var subType Type
		var initNode *cparser.Initialiser

		switch node.Type {
		case cparser.CompEntryTypeAnon:
			fieldType, err := typ.Field(i)
			if err != nil {
				return nil, err
			}

			subType = fieldType
			initNode = node.Anon.Initialiser

		case cparser.CompEntryTypeLabelled:
			if len(node.Labelled.EntryLabelField) == 0 {
				return nil, fmt.Errorf("labelled expression cannot have no label field")
			}

			for _, n := range node.Labelled.EntryLabelField {
				names = append(names, FieldName(n.C.IDEN))
			}

			if typ.Kind != KindStruct {
				return nil, fmt.Errorf("%v is not a struct so called take label %v", typ, names)
			}

			fieldType, ok := fieldType(typ, names)
			if !ok {
				return nil, fmt.Errorf("%v does not have field %v", typ, names)
			}

			subType = fieldType
			initNode = node.Labelled.Initialiser

			// jump to labelled field
			i = typ.Struct.FieldIndex(names[0])
		}

		init, err := b.toInitialiser(subType, initNode)
		if err != nil {
			return nil, err
		}

		i++

		// type check TODO

		entries = append(entries, &ListEntry{
			Name: names,
			Init: init,
		})
	}

	return &InitList{
		Entries: entries,
	}, nil
}

func fieldType(t Type, names []FieldName) (Type, bool) {
	for _, f := range t.Struct.Fields {
		if f.Name == names[0] {
			if len(names) == 1 {
				return f.Type, true
			}

			return fieldType(f.Type, names[1:])
		}
	}

	return Type{}, false
}

func (b *builder) toFuncCall(call *cparser.SubExpr_FuncCallOption) (*FuncCall, error) {
	var params []*cparser.Expr
	if call.Params != nil {
		params = append(params, call.Params.Params.Expr)

		for _, x := range call.Params.Params.CommaExpr {
			params = append(params, x.CommaExpr.Expr)
		}
	}

	var args []*Expr
	for _, e := range params {
		arg, err := b.toExpr(e)
		if err != nil {
			return nil, err
		}

		args = append(args, arg)
	}

	return &FuncCall{
		Func: FuncName(call.IDEN),
		Args: args,
	}, nil
}

func (b *builder) toIf(i *cparser.Statement_IfOption) (*If, error) {
	expr, err := b.toExpr(i.Expr)
	if err != nil {
		return nil, err
	}

	if expr.Type.Prim != PrimBool {
		return nil, fmt.Errorf("if condition must be a boolean")
	}

	ifStatement, err := b.toStatement(i.Statement)
	if err != nil {
		return nil, err
	}

	var elseStatement *Statement

	if i.Else != nil {
		elseStatement, err = b.toStatement(i.Else.Else.Statement)
		if err != nil {
			return nil, err
		}
	}

	return &If{
		Condition:     expr,
		Statement:     ifStatement,
		ElseStatement: elseStatement,
	}, nil
}

func (b *builder) fromWhile(w *cparser.Statement_WhileOption) (*Loop, error) {
	expr, err := b.toExpr(w.Expr)
	if err != nil {
		return nil, err
	}

	s, err := b.toStatement(w.Statement)
	if err != nil {
		return nil, err
	}

	return &Loop{
		Condition: expr,
		Body:      s,
	}, nil
}

func (b *builder) toFor(f *cparser.Statement_ForOption) (*Loop, error) {
	b.newScope()
	defer b.dropScope()

	init, err := b.toExpr(f.Expr0)
	if err != nil {
		return nil, err
	}

	expr, err := b.toExpr(f.Expr1)
	if err != nil {
		return nil, err
	}

	action, err := b.toExpr(f.Expr2)
	if err != nil {
		return nil, err
	}

	body, err := b.toStatement(f.Statement)
	if err != nil {
		return nil, err
	}

	return &Loop{
		Init:      init,
		Condition: expr,
		Action:    action,
		Body:      body,
	}, nil
}

func (b *builder) toStructDef(td *cparser.Declaration_StructDefOption) error {
	var vars []StructField
	structVars := map[cparser.IDEN]bool{}

	for _, a := range td.VarDecColon {
		t := a.C.VarDec.VarDec.Type
		def := a.C.VarDec.VarDec.VariableDef

		fieldName := varDefName(def)

		_, ok := structVars[fieldName]
		if ok {
			return fmt.Errorf("duplicate field name %s on %s", fieldName, td.IDEN)
		}

		structVars[fieldName] = true

		raw, err := b.varDefToRaw(t, def)
		if err != nil {
			return err
		}

		typ, err := b.toType(raw, false)
		if err != nil {
			return err
		}

		vars = append(vars, StructField{
			Name: FieldName(fieldName),
			Type: typ,
		})
	}

	// todo check exists

	st := StructType{
		Name:   TypeName(td.IDEN),
		Fields: vars,
	}

	b.scope().structs[td.IDEN] = Type{
		Kind:   KindStruct,
		Struct: st,
	}

	return nil
}

func (b *builder) toInitialiser(typ Type, init *cparser.Initialiser) (*Initialiser, error) {
	switch init.Type {
	case cparser.InitialiserTypeExpr:
		expr, err := b.toExpr(init.Expr.Expr)
		if err != nil {
			return nil, err
		}

		castExpr, err := checkAssignTypesAndCast(typ, expr)
		if err != nil {
			return nil, err
		}

		return &Initialiser{
			Expr: castExpr,
		}, nil

	case cparser.InitialiserTypeList:
		cl, err := b.toInitList(typ, init.List.CompEntries)
		if err != nil {
			return nil, err
		}

		// TODO: check compatible

		return &Initialiser{
			List: cl,
		}, nil

	default:
		panic("invalid initialiser")
	}
}

func (b *builder) newVar(iden cparser.IDEN, typ Type, constant bool) Var {
	b.nextVarID++

	return Var{
		ID:    b.nextVarID,
		Name:  VarName(iden),
		Type:  typ,
		Const: constant,
	}
}

func (b *builder) toSwitch(s *cparser.Statement_SwitchOption) (*Switch, error) {
	check, err := b.toExpr(s.Expr)
	if err != nil {
		return nil, err
	}

	var cases []*SwitchCase
	var defaultS []*Statement

	for _, sc := range s.SwitchCases {
		switch sc.Type {
		case cparser.SwitchCasesTypeD:
			for _, x := range sc.D.Statement {
				s, err := b.toStatement(x)
				if err != nil {
					return nil, err
				}

				defaultS = append(defaultS, s)
			}

		case cparser.SwitchCasesTypeC:
			scExpr, err := b.toExpr(sc.C.Expr)
			if err != nil {
				return nil, err
			}

			var scStatements []*Statement
			for _, x := range sc.C.Statement {
				scStatement, err := b.toStatement(x)
				if err != nil {
					return nil, err
				}

				scStatements = append(scStatements, scStatement)
			}

			cases = append(cases, &SwitchCase{
				Expr: scExpr,
				Body: scStatements,
			})
		}
	}

	return &Switch{
		Check:   check,
		Cases:   cases,
		Default: defaultS,
	}, nil
}

func (b *builder) fromCompoundExpr(comp *cparser.Expr_CompOption) (*Expr, error) {
	switch comp.CompExpr.Type {
	case cparser.CompExprTypeCompExpr:
		return b.fromOperatorExp(comp.CompExpr.CompExpr)
	case cparser.CompExprTypeIncr:
		subExpr, err := b.fromSubExpr(comp.CompExpr.Incr.SubExpr)
		if err != nil {
			return nil, err
		}

		return toAddSub1Op(subExpr, NumOpAdd), nil
	case cparser.CompExprTypeDecr:
		subExpr, err := b.fromSubExpr(comp.CompExpr.Decr.SubExpr)
		if err != nil {
			return nil, err
		}

		return toAddSub1Op(subExpr, NumOpSub), nil
	}

	panic("invalid comp expr")
}

func toAddSub1Op(subExpr *Expr, op NumericOp) *Expr {
	var intVal int64 = 1

	// TODO check is int
	numExpr := &Expr{
		Type: subExpr.Type,
		Numeric: &NumericOpExpr{
			Left: subExpr,
			Op:   op,
			Right: &Expr{
				Type:    subExpr.Type,
				Literal: &intVal, // todo other types
			},
		},
	}

	return &Expr{
		Type: subExpr.Type,
		Assign: &Assign{
			To:   subExpr,
			Expr: numExpr,
		},
	}
}

var assignOperations = map[cparser.OperatorType]bool{
	cparser.OperatorTypeAssign:       true,
	cparser.OperatorTypeAdd_equals:   true,
	cparser.OperatorTypeMinus_equals: true,
}

func (b *builder) fromOperatorExp(compExpr *cparser.CompExpr_CompExprOption) (*Expr, error) {
	rightExpr, err := b.toExpr(compExpr.Expr)
	if err != nil {
		return nil, err
	}

	leftExpr, err := b.fromSubExpr(compExpr.SubExpr)
	if err != nil {
		return nil, err
	}

	if assignOperations[compExpr.Operator.Type] {
		return b.fromAssignOperatorExpr(leftExpr, rightExpr, compExpr.Operator.Type)
	}

	leftExpr, rightExpr, err = checkBinaryTypesAndCast(leftExpr, rightExpr)
	if err != nil {
		return nil, err
	}

	op, ok := compareOp[compExpr.Operator.Type]
	if ok {
		return &Expr{
			Type: boolType(),
			Compare: &CompareOpExpr{
				Left:  leftExpr,
				Op:    op,
				Right: rightExpr,
			},
		}, nil
	}

	// todo: check for casts

	lp := leftExpr.Type.Kind == KindPointer
	rp := rightExpr.Type.Kind == KindPointer

	if lp && rp {
		return nil, fmt.Errorf("cannot add 2 pointers")
	}

	numOp, ok := numericalOps[compExpr.Operator.Type]
	if !ok {
		return nil, fmt.Errorf("unknown operator %v", compExpr.Operator.Type)
	}

	if lp || rp {
		if rp {
			if numOp != NumOpAdd {
				return nil, fmt.Errorf("cannot perform %v on pointer", numOp)
			}

			// add is supported either way so swap them and assume left is the pointer
			leftExpr, rightExpr = rightExpr, leftExpr
		}
	}

	return &Expr{
		Type: leftExpr.Type,
		Numeric: &NumericOpExpr{
			Left:  leftExpr,
			Op:    numOp,
			Right: rightExpr,
		},
	}, nil
}

func (b *builder) processDeclaration(d *cparser.Declaration) error {
	switch d.Type {
	case cparser.DeclarationTypeVarDec:
		_, err := b.declareVar(d.VarDec.VarDec.VarDec.Type, d.VarDec.VarDec.VarDec.VariableDef, false)
		return err
	case cparser.DeclarationTypeStructDef:
		return b.toStructDef(d.StructDef)
	case cparser.DeclarationTypeTypedef:
		variable := typedefVariableDef(d.Typedef.TypedefVariableDef)

		raw, err := b.varDefToRaw(d.Typedef.Type, variable)
		if err != nil {
			return err
		}

		typ, err := b.toType(raw, false)
		if err != nil {
			return err
		}

		name := varDefName(variable)

		b.scope().types[name] = typ
		return nil
	}

	panic("unreachable")
}

func (b *builder) toSizeOf(s *cparser.SizeofArgs) (*Expr, error) {
	switch s.Type {
	case cparser.SizeofArgsTypePt:
		raw, err := b.paramTypeToRaw(s.Pt.ParameterisedType.TypeArg.Type, s.Pt.ParameterisedType.TypeArg.TypeArgs)
		if err != nil {
			return nil, err
		}

		typ, err := b.toType(raw, false)
		if err != nil {
			return nil, err
		}

		intVal := int64(int64(typ.Size()))

		return &Expr{
			Type:    int64Type(), // TODO should be a size type?
			Literal: &intVal,
		}, nil
	case cparser.SizeofArgsTypeExpr:
		e, err := b.toExpr(s.Expr.Expr)
		if err != nil {
			return nil, err
		}

		intVal := int64(e.Type.Size())

		return &Expr{
			Type:    int64Type(), // TODO should be a size type?
			Literal: &intVal,
		}, nil
	}

	panic("invalid")
}

func (b *builder) fromAssignOperatorExpr(leftExpr *Expr, rightExpr *Expr, operatorType cparser.OperatorType) (*Expr, error) {
	if !leftExpr.Writeable() {
		return nil, fmt.Errorf("cannot assign to expression %v", leftExpr)
	}

	castExpr, err := checkAssignTypesAndCast(leftExpr.Type, rightExpr)
	if err != nil {
		return nil, err
	}

	switch operatorType {
	case cparser.OperatorTypeAssign:
		return &Expr{
			Type: leftExpr.Type,
			Assign: &Assign{
				To:   leftExpr,
				Expr: castExpr,
			},
		}, nil
	case cparser.OperatorTypeAdd_equals:
		return &Expr{
			Type: leftExpr.Type,
			Assign: &Assign{
				To: leftExpr,
				Expr: &Expr{
					Type: leftExpr.Type,
					Numeric: &NumericOpExpr{
						Left:  leftExpr,
						Op:    NumOpAdd,
						Right: castExpr,
					},
				},
			},
		}, nil
	case cparser.OperatorTypeMinus_equals:
		return &Expr{
			Type: leftExpr.Type,
			Assign: &Assign{
				To: leftExpr,
				Expr: &Expr{
					Type: leftExpr.Type,
					Numeric: &NumericOpExpr{
						Left:  leftExpr,
						Op:    NumOpSub,
						Right: castExpr,
					},
				},
			},
		}, nil
	}

	panic("invalid")
}

func int64Type() Type {
	return Type{Kind: KindPrimitive, Prim: PrimInt64}
}

func boolType() Type {
	return Type{Kind: KindPrimitive, Prim: PrimBool}
}

func charType() Type {
	return Type{Kind: KindPrimitive, Prim: PrimChar}
}

func newScope() *Scope {
	return &Scope{
		vars:    make(map[cparser.IDEN]Var),
		structs: make(map[cparser.IDEN]Type),
		types:   make(map[cparser.IDEN]Type),
	}
}

func checkBinaryTypesAndCast(l, r *Expr) (*Expr, *Expr, error) {
	if l.Type.Equals(r.Type) {
		return l, r, nil
	}

	if l.Type.Kind != r.Type.Kind {
		pointer := l.Type.Kind == KindPointer || r.Type.Kind == KindPointer
		prim := l.Type.Kind == KindPrimitive || r.Type.Kind == KindPrimitive
		array := l.Type.Kind == KindArray || r.Type.Kind == KindArray

		if pointer && prim {
			return l, r, nil
		}

		if pointer && array {
			return l, r, nil
		}

		return nil, nil, fmt.Errorf("cannot compare %s with %s", l.Type, r.Type)
	}

	if l.Type.Kind == KindPrimitive {
		if l.Type.Prim.Higher(r.Type.Prim) {
			return l, castExpr(r, l.Type), nil
		} else {
			return castExpr(l, r.Type), r, nil
		}
	}

	return nil, nil, fmt.Errorf("incompatible types: %v -- %v", l.Type, r.Type)
}

func checkAssignTypesAndCast(l Type, r *Expr) (*Expr, error) {
	if l.Equals(r.Type) {
		return r, nil
	}

	if l.Kind != r.Type.Kind {
		pointer := l.Kind == KindPointer || r.Type.Kind == KindPointer
		prim := l.Kind == KindPrimitive || r.Type.Kind == KindPrimitive
		array := l.Kind == KindArray || r.Type.Kind == KindArray

		if pointer && prim {
			return r, nil
		}

		if pointer && array {
			return r, nil
		}

		return nil, fmt.Errorf("cannot compare %s with %s", l, r.Type)
	}

	if l.Kind == KindPrimitive {
		if r.Literal != nil {
			// I can just change the type here instead of an actual cast step
		}
		return castExpr(r, l), nil
	}

	return nil, fmt.Errorf("incompatible assign types: %v -- %v", l, r.Type)
}

// todo delete?
func checkTypes(l, r Type) error {
	if l.Kind != r.Kind {
		pointer := l.Kind == KindPointer || r.Kind == KindPointer
		prim := l.Kind == KindPrimitive || r.Kind == KindPrimitive
		array := l.Kind == KindArray || r.Kind == KindArray

		if pointer && prim {
			return nil
		}

		if pointer && array {
			return nil
		}

		return fmt.Errorf("cannot compare %s with %s", l, r)
	}

	return nil
}

func castExpr(e *Expr, t Type) *Expr {
	return &Expr{
		Type: t,
		Cast: &Cast{
			To:   t,
			Expr: e,
		},
	}
}
