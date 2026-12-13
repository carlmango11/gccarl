package compiler

import (
	"fmt"
	"log"

	"github.com/carlmango11/gccarl/gccarl/semantic"
)

func (c *Compiler) compileFuncDef(f *semantic.FuncDef) (*Instrs, error) {
	log.Printf("=== compiling function: %s", f.Name)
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

	hasReturn := len(f.Statements) > 0 && f.Statements[len(f.Statements)-1].Return != nil
	if !hasReturn {
		if f.ReturnType.Kind != semantic.KindVoid && f.Name != "main" {
			return nil, fmt.Errorf("missing return statement for %s function", f.Name)
		}

		err := c.compileReturn(body, nil)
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

		c.registers.reserve(instrs, paramReg[i])

		if expr.Type.Kind == semantic.KindArray {
			instrs.lea(paramLocs[i], paramReg[i])
		} else {
			size := fc.Args[i].Type.Size()
			instrs.movLocToReg(size, paramLocs[i], paramReg[i])
		}

		c.registers.free(paramReg[i])
		c.freeLocation(paramLocs[i])
	}

	instrs.addInstr("call %s", fc.Func)

	retType := c.funcs[fc.Func].ReturnType
	if retType.Kind == semantic.KindVoid {
		return nil, nil
	}

	return regLocation(RegA), nil
}
