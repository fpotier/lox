package runtime

import (
	"fmt"

	"github.com/fpotier/lox/pkg/ast"
	"github.com/fpotier/lox/pkg/loxerror"
)

type LoxFunction struct {
	Declaration   *ast.FunctionStatement
	Closure       *Environment
	isConstructor bool
	className     string
}

func NewLoxFunction(
	declaration *ast.FunctionStatement,
	closure *Environment,
	isConstructor bool,
) *LoxFunction {
	return &LoxFunction{
		Declaration:   declaration,
		Closure:       closure,
		isConstructor: isConstructor,
		className:     "",
	}
}
func (f *LoxFunction) setClassName(className string) { f.className = className }
func (f *LoxFunction) Kind() ast.Kind                { return ast.Function }
func (f *LoxFunction) IsTruthy() bool                { return true }

func (f *LoxFunction) String() string { return fmt.Sprintf("<fn %s>", f.Declaration.Name.Lexeme) }
func (f *LoxFunction) Name() string {
	if len(f.className) == 0 {
		return f.Declaration.Name.Lexeme
	}

	return f.className + "::" + f.Declaration.Name.Lexeme
}
func (f *LoxFunction) Equals(v ast.LoxValue) bool {
	if v, ok := v.(*LoxFunction); ok {
		return f.Closure == v.Closure
	}
	return false
}

func (f *LoxFunction) Call(
	i *Interpreter,
	arguments []ast.LoxValue,
) (ast.LoxValue, loxerror.LoxError) {
	environment := NewSubEnvironment(f.Closure)
	for i := range f.Declaration.Parameters {
		environment.Define(f.Declaration.Parameters[i].Lexeme, arguments[i])
	}

	returned, err := i.executeBlock(f.Declaration.Body, environment)
	if err != nil {
		return nil, err
	}

	if f.isConstructor {
		return f.Closure.GetAt(0, "this"), nil
	} else if returned == nil {
		// no explicitly return and no errors means the function should return nil
		return ast.NilVal, nil
	}
	return returned, nil
}
func (f *LoxFunction) Arity() int { return len(f.Declaration.Parameters) }

func (f *LoxFunction) Bind(this *LoxInstance) *LoxFunction {
	environment := NewSubEnvironment(f.Closure)
	environment.Define("this", this)

	boundFunction := NewLoxFunction(f.Declaration, environment, f.isConstructor)

	return boundFunction
}
