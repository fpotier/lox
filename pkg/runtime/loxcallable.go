package runtime

import (
	"github.com/fpotier/lox/pkg/ast"
	"github.com/fpotier/lox/pkg/loxerror"
)

type LoxCallable interface {
	Call(interpreter *Interpreter, arguments []ast.LoxValue) (ast.LoxValue, loxerror.LoxError)
	Arity() int
	Name() string
}

type CallableCode func(*Interpreter, []ast.LoxValue) ast.LoxValue
