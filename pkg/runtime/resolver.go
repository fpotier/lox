package runtime

import (
	"fmt"
	"slices"

	"github.com/fpotier/lox/pkg/ast"
	"github.com/fpotier/lox/pkg/lexer"
	"github.com/fpotier/lox/pkg/loxerror"
)

type FunctionType uint8

const (
	NoFunc FunctionType = iota
	Func
	Method
	Constructor
)

type ClassType uint8

const (
	NoClass ClassType = iota
	InClass
	InSubClass
)

type Resolver struct {
	errorFormatter   loxerror.ErrorFormatter
	interpreter      *Interpreter
	scopes           []map[string]bool
	currentFnType    FunctionType
	currentClassType ClassType
}

func NewResolver(errorFormatter loxerror.ErrorFormatter, i *Interpreter) *Resolver {
	r := Resolver{
		errorFormatter:   errorFormatter,
		interpreter:      i,
		scopes:           make([]map[string]bool, 0),
		currentFnType:    NoFunc,
		currentClassType: NoClass,
	}

	return &r
}

func (r *Resolver) ResolveProgram(program []ast.Statement) {
	for _, statement := range program {
		r.resolveStatement(statement)
	}
}

func (r *Resolver) resolveStatement(statement ast.Statement) {
	switch v := statement.(type) {
	case *ast.BlockStatement:
		r.resolveBlockStatement(v)
	case *ast.ClassStatement:
		r.resolveClassStatement(v)
	case *ast.ExpressionStatement:
		r.resolveExpressionStatement(v)
	case *ast.FunctionStatement:
		r.resolveFunctionStatement(v)
	case *ast.IfStatement:
		r.resolveIfStatement(v)
	case *ast.PrintStatement:
		r.resolvePrintStatement(v)
	case *ast.ReturnStatement:
		r.resolveReturnStatement(v)
	case *ast.VariableStatement:
		r.resolveVariableStatement(v)
	case *ast.WhileStatement:
		r.resolveWhileStatement(v)
	case nil:
		panic("unexpected nil ast.Statement")
	default:
		panic(fmt.Sprintf("unexpected ast.Statement: %#v", v))
	}
}

func (r *Resolver) resolveExpression(expression ast.Expression) {
	switch v := expression.(type) {
	case *ast.AssignmentExpression:
		r.resolveAssignmentExpression(v)
	case *ast.BinaryExpression:
		r.resolveBinaryExpression(v)
	case *ast.CallExpression:
		r.resolveCallExpression(v)
	case *ast.GetExpression:
		r.resolveGetExpression(v)
	case *ast.GroupingExpression:
		r.resolveGroupingExpression(v)
	case *ast.LiteralExpression:
	case *ast.LogicalExpression:
		r.resolveLogicalExpression(v)
	case *ast.SetExpression:
		r.resolveSetExpression(v)
	case *ast.SuperExpression:
		r.resolveSuperExpression(v)
	case *ast.ThisExpression:
		r.resolveThisExpression(v)
	case *ast.UnaryExpression:
		r.resolveUnaryExpression(v)
	case *ast.VariableExpression:
		r.resolveVariableExpression(v)
	case nil:
		panic("unexpected nil ast.Expression")
	default:
		panic(fmt.Sprintf("unexpected ast.Expression: %#v", v))
	}
}

func (r *Resolver) resolveAssignmentExpression(e *ast.AssignmentExpression) {
	r.resolveExpression(e.Value)
	r.resolveLocal(e, e.Name)
}

func (r *Resolver) resolveBinaryExpression(e *ast.BinaryExpression) {
	r.resolveExpression(e.LHS)
	r.resolveExpression(e.RHS)
}

func (r *Resolver) resolveCallExpression(e *ast.CallExpression) {
	r.resolveExpression(e.Callee)

	for _, argument := range e.Args {
		r.resolveExpression(argument)
	}
}

func (r *Resolver) resolveGetExpression(e *ast.GetExpression) {
	r.resolveExpression(e.Object)
}

func (r *Resolver) resolveGroupingExpression(e *ast.GroupingExpression) {
	r.resolveExpression(e.Expr)
}

func (r *Resolver) resolveLogicalExpression(e *ast.LogicalExpression) {
	r.resolveExpression(e.LHS)
	r.resolveExpression(e.RHS)
}

func (r *Resolver) resolveSetExpression(e *ast.SetExpression) {
	r.resolveExpression(e.Value)
	r.resolveExpression(e.Object)
}

func (r *Resolver) resolveSuperExpression(e *ast.SuperExpression) {
	if r.currentClassType == NoClass {
		r.errorFormatter.PushError(NewInvalidSuper(e.Keyword.Line, "outside of a class"))
	} else if r.currentClassType != InSubClass {
		r.errorFormatter.PushError(NewInvalidSuper(e.Keyword.Line, "in a class with no superclass"))
	}

	r.resolveLocal(e, e.Keyword)
}

func (r *Resolver) resolveThisExpression(e *ast.ThisExpression) {
	if r.currentClassType == NoClass {
		r.errorFormatter.PushError(NewInvalidThis(e.Keyword.Line, "outside of a class"))
	}

	r.resolveLocal(e, e.Keyword)
}

func (r *Resolver) resolveUnaryExpression(e *ast.UnaryExpression) {
	r.resolveExpression(e.RHS)
}

func (r *Resolver) resolveVariableExpression(e *ast.VariableExpression) {
	if len(r.scopes) > 0 {
		if declared, ok := r.scopes[len(r.scopes)-1][e.Name.Lexeme]; ok && !declared {
			r.errorFormatter.PushError(NewUninitializedRead(e.Name.Line))
		}
	}

	r.resolveLocal(e, e.Name)
}

func (r *Resolver) resolveBlockStatement(s *ast.BlockStatement) {
	r.beginScope()
	for _, statement := range s.Statements {
		r.resolveStatement(statement)
	}
	r.endScope()
}

func (r *Resolver) resolveClassStatement(s *ast.ClassStatement) {
	enclosingClass := r.currentClassType
	r.currentClassType = InClass

	r.declare(s.Name)
	r.define(s.Name)

	if s.Superclass != nil {
		r.currentClassType = InSubClass
		if s.Name.Lexeme == s.Superclass.Name.Lexeme {
			r.errorFormatter.PushError(
				NewInvalidInheritance(s.Superclass.Name.Line, "A class can't inherit from itself"),
			)
		}
		r.resolveExpression(s.Superclass)

		r.beginScope()
		r.scopes[len(r.scopes)-1]["super"] = true
	}

	r.beginScope()
	r.scopes[len(r.scopes)-1]["this"] = true
	for _, method := range s.Methods {
		fnType := Method
		if method.Name.Lexeme == "init" {
			fnType = Constructor
		}
		r.resolveFunction(*method, fnType)
	}
	r.endScope()

	if s.Superclass != nil {
		r.endScope()
	}

	r.currentClassType = enclosingClass
}

func (r *Resolver) resolveExpressionStatement(s *ast.ExpressionStatement) {
	r.resolveExpression(s.Expression)
}

func (r *Resolver) resolveFunctionStatement(s *ast.FunctionStatement) {
	r.declare(s.Name)
	r.define(s.Name)

	r.resolveFunction(*s, Func)
}

func (r *Resolver) resolveIfStatement(s *ast.IfStatement) {
	r.resolveExpression(s.Condition)
	r.resolveStatement(s.ThenCode)
	if s.ElseCode != nil {
		r.resolveStatement(s.ElseCode)
	}
}

func (r *Resolver) resolvePrintStatement(s *ast.PrintStatement) {
	r.resolveExpression(s.Expression)
}

func (r *Resolver) resolveReturnStatement(s *ast.ReturnStatement) {
	if r.currentFnType == NoFunc {
		r.errorFormatter.PushError(NewInvalidReturn(s.Keyword.Line, "top-level code"))
	}

	if s.Value != nil {
		if r.currentFnType == Constructor {
			r.errorFormatter.PushError(NewInvalidReturn(s.Keyword.Line, "constructor"))
		}

		r.resolveExpression(s.Value)
	}
}

func (r *Resolver) resolveVariableStatement(s *ast.VariableStatement) {
	r.declare(s.Name)
	if s.Initializer != nil {
		r.resolveExpression(s.Initializer)
	}
	r.define(s.Name)
}

func (r *Resolver) resolveWhileStatement(s *ast.WhileStatement) {
	r.resolveExpression(s.Condition)
	r.resolveStatement(s.Body)
}

func (r *Resolver) resolveLocal(e ast.Expression, name lexer.Token) {
	for i, scope := range slices.Backward(r.scopes) {
		if _, ok := scope[name.Lexeme]; ok {
			r.interpreter.resolve(e, len(r.scopes)-1-i)
			return
		}
	}
}

func (r *Resolver) resolveFunction(function ast.FunctionStatement, kind FunctionType) {
	enclosingFunction := r.currentFnType
	r.currentFnType = kind

	r.beginScope()
	for _, parameter := range function.Parameters {
		r.declare(parameter)
		r.define(parameter)
	}
	for _, statement := range function.Body {
		r.resolveStatement(statement)
	}
	r.endScope()

	r.currentFnType = enclosingFunction
}

func (r *Resolver) beginScope() { r.scopes = append(r.scopes, make(map[string]bool)) }
func (r *Resolver) endScope()   { r.scopes = r.scopes[:len(r.scopes)-1] }

func (r *Resolver) declare(name lexer.Token) {
	if len(r.scopes) > 0 {
		if _, ok := r.scopes[len(r.scopes)-1][name.Lexeme]; ok {
			r.errorFormatter.PushError(NewVariableRedeclaration(name.Line, name.Lexeme))
		}
		r.scopes[len(r.scopes)-1][name.Lexeme] = false
	}
}

func (r *Resolver) define(name lexer.Token) {
	if len(r.scopes) > 0 {
		r.scopes[len(r.scopes)-1][name.Lexeme] = true
	}
}
