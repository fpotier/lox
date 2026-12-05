package runtime

import (
	"github.com/fpotier/lox/pkg/ast"
	"github.com/fpotier/lox/pkg/lexer"
	"github.com/fpotier/lox/pkg/loxerror"
)

type Environment struct {
	enclosing *Environment
	symbols   map[string]ast.LoxValue
}

func NewEnvironment() *Environment {
	return &Environment{
		enclosing: nil,
		symbols:   nil,
	}
}

func NewSubEnvironment(enclosing *Environment) *Environment {
	return &Environment{
		enclosing: enclosing,
		symbols:   nil,
	}
}

func (e *Environment) Define(name string, value ast.LoxValue) {
	// Note: redeclaring a top-level (global) variable is allowed
	if e.symbols == nil {
		e.symbols = make(map[string]ast.LoxValue)
	}
	e.symbols[name] = value
}

func (e *Environment) Get(name lexer.Token) (ast.LoxValue, loxerror.LoxError) {
	if val, ok := e.symbols[name.Lexeme]; ok {
		return val, nil
	}

	if e.enclosing != nil {
		return e.enclosing.Get(name)
	}

	return nil, NewUndefinedVariable(name.Line, name.Lexeme)
}

func (e *Environment) GetAt(distance int, name string) ast.LoxValue {
	return e.ancestor(distance).symbols[name]
}

func (e *Environment) Assign(name lexer.Token, value ast.LoxValue) loxerror.LoxError {
	if _, ok := e.symbols[name.Lexeme]; ok {
		e.symbols[name.Lexeme] = value
		return nil
	}

	if e.enclosing != nil {
		return e.enclosing.Assign(name, value)
	}

	return NewUndefinedVariable(name.Line, name.Lexeme)
}

func (e *Environment) AssignAt(distance int, name lexer.Token, value ast.LoxValue) {
	e.ancestor(distance).symbols[name.Lexeme] = value
}

func (e *Environment) ancestor(distance int) *Environment {
	env := e
	for range distance {
		env = env.enclosing
	}

	return env
}
