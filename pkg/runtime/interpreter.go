//go:generate go run ../../cmd/code-generator runtime

package runtime

import (
	"fmt"
	"io"

	"github.com/fpotier/lox/pkg/ast"
	"github.com/fpotier/lox/pkg/lexer"
	"github.com/fpotier/lox/pkg/loxerror"
)

type Interpreter struct {
	HadRuntimeError bool
	ErrorFormatter  loxerror.ErrorFormatter
	OutputStream    io.Writer
	globals         *Environment
	environment     *Environment
	locals          map[ast.Expression]int
}

func NewInterpreter(outputStream io.Writer, errorFormatter loxerror.ErrorFormatter) *Interpreter {
	i := Interpreter{
		HadRuntimeError: false,
		ErrorFormatter:  errorFormatter,
		OutputStream:    outputStream,
		globals:         NewEnvironment(),
		environment:     nil,
		locals:          make(map[ast.Expression]int),
	}
	i.environment = i.globals

	for _, nativeFunction := range builtinNativeFunctions {
		i.globals.Define(nativeFunction.name, nativeFunction)
	}

	return &i
}

func (i *Interpreter) Eval(statements []ast.Statement) {
	for _, statement := range statements {
		returned, err := i.execute(statement)
		if err != nil {
			i.HadRuntimeError = true
			i.ErrorFormatter.PushError(err)
			break
		}
		if returned != nil {
			break
		}
	}
}

func (i *Interpreter) evalAssignmentExpression(
	assignmentExpression *ast.AssignmentExpression,
) (ast.LoxValue, loxerror.LoxError) {
	value, err := i.evaluate(assignmentExpression.Value)
	if err != nil {
		return nil, err
	}

	if distance, ok := i.locals[assignmentExpression]; ok {
		i.environment.AssignAt(distance, assignmentExpression.Name, value)
	} else {
		if err := i.globals.Assign(assignmentExpression.Name, value); err != nil {
			return nil, err
		}
	}
	return value, nil
}

func (i *Interpreter) evalBinaryExpression(
	binaryExpression *ast.BinaryExpression,
) (ast.LoxValue, loxerror.LoxError) {
	lhs, err := i.evaluate(binaryExpression.LHS)
	if err != nil {
		return nil, err
	}

	rhs, err := i.evaluate(binaryExpression.RHS)
	if err != nil {
		return nil, err
	}

	lhsKind := lhs.Kind()
	rhsKind := rhs.Kind()
	switch binaryExpression.Operator.Type {
	case lexer.Plus:
		switch {
		case lhsKind == ast.Number && rhsKind == ast.Number:
			return ast.NewNumberValue(
				lhs.(*ast.NumberValue).Value + rhs.(*ast.NumberValue).Value,
			), nil
		case lhsKind == ast.String && rhsKind == ast.String:
			return ast.NewStringValue(
				lhs.(*ast.StringValue).Value + rhs.(*ast.StringValue).Value,
			), nil
		default:
			return nil, NewUnsupportedBinaryOperation(
				binaryExpression.Operator.Line,
				binaryExpression.Operator.Lexeme,
				ast.KindString[lhsKind],
				ast.KindString[rhsKind],
			)
		}
	case lexer.Dash,
		lexer.Star,
		lexer.Slash,
		lexer.Greater,
		lexer.GreaterEqual,
		lexer.Less,
		lexer.LessEqual:
		if lhsKind != ast.Number || rhsKind != ast.Number {
			return nil, NewUnsupportedBinaryOperation(
				binaryExpression.Operator.Line,
				binaryExpression.Operator.Lexeme,
				ast.KindString[lhs.Kind()],
				ast.KindString[rhs.Kind()],
			)
		}
		l := lhs.(*ast.NumberValue).Value
		r := rhs.(*ast.NumberValue).Value
		return evalNumericBinary(binaryExpression.Operator.Type, l, r), nil
	case lexer.EqualEqual:
		return ast.NewBooleanValue(lhs.Equals(rhs)), nil
	case lexer.BangEqual:
		return ast.NewBooleanValue(!lhs.Equals(rhs)), nil
	default:
		panic(fmt.Sprintf("unexpected lexer.TokenType: %#v", binaryExpression.Operator.Type))
	}
}

func (i *Interpreter) evalCallExpression(
	callExpression *ast.CallExpression,
) (ast.LoxValue, loxerror.LoxError) {
	callee, err := i.evaluate(callExpression.Callee)
	if err != nil {
		return nil, err
	}

	arguments := make([]ast.LoxValue, 0, len(callExpression.Args))
	for _, argument := range callExpression.Args {
		argValue, err := i.evaluate(argument)
		if err != nil {
			return nil, err
		}
		arguments = append(arguments, argValue)
	}

	if function, ok := callee.(LoxCallable); ok {
		if function.Arity() != len(arguments) {
			return nil, NewBadArity(
				callExpression.Position.Line,
				function.Name(),
				function.Arity(),
				len(arguments),
			)
		}
		returnVal, err := function.Call(i, arguments)
		if err != nil {
			return nil, err
		}
		return returnVal, nil
	}
	return nil, NewNotCallable(callExpression.Position.Line)
}

func (i *Interpreter) evalGetExpression(
	getExpression *ast.GetExpression,
) (ast.LoxValue, loxerror.LoxError) {
	object, err := i.evaluate(getExpression.Object)
	if err != nil {
		return nil, err
	}

	if object, ok := object.(*LoxInstance); ok {
		field, err := object.Get(getExpression.Name)
		if err != nil {
			return nil, err
		}
		return field, nil
	}

	return nil, NewInvalidSetGet(getExpression.Name.Line)
}

func (i *Interpreter) evalGroupingExpression(
	groupingExpression *ast.GroupingExpression,
) (ast.LoxValue, loxerror.LoxError) {
	return i.evaluate(groupingExpression.Expr)
}

func (i *Interpreter) evalLiteralExpression(
	literalExpression *ast.LiteralExpression,
) (ast.LoxValue, loxerror.LoxError) {
	return literalExpression.LoxValue(), nil
}

func (i *Interpreter) evalLogicalExpression(
	logicalExpression *ast.LogicalExpression,
) (ast.LoxValue, loxerror.LoxError) {
	lhs, err := i.evaluate(logicalExpression.LHS)
	if err != nil {
		return nil, err
	}

	var val ast.LoxValue
	switch {
	case logicalExpression.Operator.Type == lexer.Or && lhs.IsTruthy():
		val = lhs
	case logicalExpression.Operator.Type == lexer.And && !lhs.IsTruthy():
		val = lhs
	default:
		val, err = i.evaluate(logicalExpression.RHS)
	}
	return val, err
}

func (i *Interpreter) evalSetExpression(
	setExpression *ast.SetExpression,
) (ast.LoxValue, loxerror.LoxError) {
	object, err := i.evaluate(setExpression.Object)
	if err != nil {
		return nil, err
	}

	if object, ok := object.(*LoxInstance); ok {
		value, err := i.evaluate(setExpression.Value)
		if err != nil {
			return nil, err
		}
		object.Set(setExpression.Name, value)
		return value, nil
	}

	return nil, NewInvalidSetGet(setExpression.Name.Line)
}

func (i *Interpreter) evalSuperExpression(
	superExpression *ast.SuperExpression,
) (ast.LoxValue, loxerror.LoxError) {
	distance := i.locals[superExpression]
	superclass := i.environment.GetAt(distance, "super").(*LoxClass)
	this := i.environment.GetAt(distance-1, "this").(*LoxInstance)
	method, ok := superclass.findMethod(superExpression.Method.Lexeme)
	if !ok {
		return nil, NewUndefinedProperty(
			superExpression.Method.Line,
			superExpression.Keyword.Lexeme,
			superclass.String(),
		)
	}

	return method.Bind(this), nil
}

func (i *Interpreter) evalThisExpression(
	thisExpression *ast.ThisExpression,
) (ast.LoxValue, loxerror.LoxError) {
	value, err := i.lookupVariable(thisExpression.Keyword, thisExpression)
	if err != nil {
		return nil, err
	}
	return value, nil
}

func (i *Interpreter) evalUnaryExpression(
	unaryExpression *ast.UnaryExpression,
) (ast.LoxValue, loxerror.LoxError) {
	rhs, err := i.evaluate(unaryExpression.RHS)
	if err != nil {
		return nil, err
	}

	switch unaryExpression.Operator.Type {
	case lexer.Bang:
		return ast.NewBooleanValue(!rhs.IsTruthy()), nil
	case lexer.Dash:
		if rhs.Kind() != ast.Number {
			return nil, NewUnsupportedUnaryOperation(
				unaryExpression.Operator.Line,
				unaryExpression.Operator.Lexeme,
				ast.KindString[rhs.Kind()],
			)
		}
		return ast.NewNumberValue(-rhs.(*ast.NumberValue).Value), nil
	default:
		panic(fmt.Sprintf("unsupported numeric operator: %v", unaryExpression.Operator.Type))
	}
}

func (i *Interpreter) evalVariableExpression(
	variableExpression *ast.VariableExpression,
) (ast.LoxValue, loxerror.LoxError) {
	value, err := i.lookupVariable(variableExpression.Name, variableExpression)
	if err != nil {
		return nil, err
	}
	return value, nil
}

func (i *Interpreter) executeBlockStatement(
	blockStatement *ast.BlockStatement,
) (ast.LoxValue, loxerror.LoxError) {
	return i.executeBlock(blockStatement.Statements, NewSubEnvironment(i.environment))
}

func (i *Interpreter) executeClassStatement(classStatement *ast.ClassStatement) loxerror.LoxError {
	var superclass *LoxClass
	if classStatement.Superclass != nil {
		result, err := i.evaluate(classStatement.Superclass)
		if err != nil {
			return err
		}
		var ok bool
		superclass, ok = result.(*LoxClass)
		if !ok {
			return NewInvalidInheritance(
				classStatement.Superclass.Name.Line,
				"Superclass must be a class",
			)
		}
	}

	i.environment.Define(classStatement.Name.Lexeme, ast.NewNilValue())

	if classStatement.Superclass != nil {
		i.environment = NewSubEnvironment(i.environment)
		i.environment.Define("super", superclass)
	}

	methods := make(map[string]*LoxFunction)
	for _, method := range classStatement.Methods {
		function := NewLoxFunction(method, i.environment, method.Name.Lexeme == "init")
		function.setClassName(classStatement.Name.Lexeme)
		methods[method.Name.Lexeme] = function
	}

	class := NewLoxClass(classStatement.Name.Lexeme, superclass, methods)

	if superclass != nil {
		i.environment = i.environment.enclosing
	}

	return i.environment.Assign(classStatement.Name, class)
}

func (i *Interpreter) executeExpressionStatement(
	expressionStatement *ast.ExpressionStatement,
) loxerror.LoxError {
	_, err := i.evaluate(expressionStatement.Expression)
	if err != nil {
		return err
	}
	return nil
}

func (i *Interpreter) executeFunctionStatement(functionStatement *ast.FunctionStatement) {
	function := NewLoxFunction(functionStatement, i.environment, false)
	i.environment.Define(functionStatement.Name.Lexeme, function)
}

func (i *Interpreter) executeIfStatement(
	ifStatment *ast.IfStatement,
) (ast.LoxValue, loxerror.LoxError) {
	conditionValue, err := i.evaluate(ifStatment.Condition)
	if err != nil {
		return nil, err
	}
	if conditionValue.IsTruthy() {
		return i.execute(ifStatment.ThenCode)
	} else if ifStatment.ElseCode != nil {
		return i.execute(ifStatment.ElseCode)
	}
	return nil, nil
}

func (i *Interpreter) executePrintStatement(printStatement *ast.PrintStatement) loxerror.LoxError {
	value, err := i.evaluate(printStatement.Expression)
	if err != nil {
		return err
	}
	fmt.Fprintf(i.OutputStream, "%s\n", value.String())
	return nil
}

func (i *Interpreter) executeReturnStatement(
	returnStatement *ast.ReturnStatement,
) (ast.LoxValue, loxerror.LoxError) {
	if returnStatement.Value != nil {
		value, err := i.evaluate(returnStatement.Value)
		if err != nil {
			return nil, err
		}
		return value, nil
	}
	return ast.NewNilValue(), nil
}

func (i *Interpreter) executeVariableStatement(
	variableStatement *ast.VariableStatement,
) loxerror.LoxError {
	var value ast.LoxValue = ast.NewNilValue()
	var err loxerror.LoxError
	if variableStatement.Initializer != nil {
		value, err = i.evaluate(variableStatement.Initializer)
		if err != nil {
			return err
		}
	}

	i.environment.Define(variableStatement.Name.Lexeme, value)
	return nil
}

func (i *Interpreter) executeWhileStatement(
	whileStatement *ast.WhileStatement,
) (ast.LoxValue, loxerror.LoxError) {
	for {
		if conditionValue, err := i.evaluate(whileStatement.Condition); err != nil {
			return nil, err
		} else if !conditionValue.IsTruthy() {
			break
		}
		if returned, err := i.execute(whileStatement.Body); returned != nil || err != nil {
			return returned, err
		}
	}
	return nil, nil
}

func (i *Interpreter) executeBlock(
	statements []ast.Statement,
	subEnvironment *Environment,
) (ast.LoxValue, loxerror.LoxError) {
	previousEnv := i.environment
	i.environment = subEnvironment
	defer func() { i.environment = previousEnv }()
	for _, statement := range statements {
		if returned, err := i.execute(statement); returned != nil || err != nil {
			return returned, err
		}
	}
	return nil, nil
}

func (i *Interpreter) execute(statement ast.Statement) (ast.LoxValue, loxerror.LoxError) {
	switch v := statement.(type) {
	case *ast.BlockStatement:
		return i.executeBlockStatement(v)
	case *ast.ClassStatement:
		return nil, i.executeClassStatement(v)
	case *ast.ExpressionStatement:
		return nil, i.executeExpressionStatement(v)
	case *ast.FunctionStatement:
		i.executeFunctionStatement(v)
		return nil, nil
	case *ast.IfStatement:
		return i.executeIfStatement(v)
	case *ast.PrintStatement:
		return nil, i.executePrintStatement(v)
	case *ast.ReturnStatement:
		return i.executeReturnStatement(v)
	case *ast.VariableStatement:
		return nil, i.executeVariableStatement(v)
	case *ast.WhileStatement:
		return i.executeWhileStatement(v)
	case nil:
		panic("unexpected nil ast.Statement")
	default:
		panic(fmt.Sprintf("unexpected ast.Statement: %#v", v))
	}
}

func (i *Interpreter) evaluate(expression ast.Expression) (ast.LoxValue, loxerror.LoxError) {
	switch v := expression.(type) {
	case *ast.AssignmentExpression:
		return i.evalAssignmentExpression(v)
	case *ast.BinaryExpression:
		return i.evalBinaryExpression(v)
	case *ast.CallExpression:
		return i.evalCallExpression(v)
	case *ast.GetExpression:
		return i.evalGetExpression(v)
	case *ast.GroupingExpression:
		return i.evalGroupingExpression(v)
	case *ast.LiteralExpression:
		return i.evalLiteralExpression(v)
	case *ast.LogicalExpression:
		return i.evalLogicalExpression(v)
	case *ast.SetExpression:
		return i.evalSetExpression(v)
	case *ast.SuperExpression:
		return i.evalSuperExpression(v)
	case *ast.ThisExpression:
		return i.evalThisExpression(v)
	case *ast.UnaryExpression:
		return i.evalUnaryExpression(v)
	case *ast.VariableExpression:
		return i.evalVariableExpression(v)
	case nil:
		panic("unexpected nil ast.Expression")
	default:
		panic(fmt.Sprintf("unexpected ast.Expression: %#v", v))
	}
}

func (i *Interpreter) resolve(e ast.Expression, depth int) {
	i.locals[e] = depth
}

func (i *Interpreter) lookupVariable(
	name lexer.Token,
	e ast.Expression,
) (ast.LoxValue, loxerror.LoxError) {
	if distance, ok := i.locals[e]; ok {
		return i.environment.GetAt(distance, name.Lexeme), nil
	}

	return i.globals.Get(name)
}

func evalNumericBinary(op lexer.TokenType, l, r float64) ast.LoxValue {
	switch op {
	case lexer.Dash:
		return ast.NewNumberValue(l - r)
	case lexer.Star:
		return ast.NewNumberValue(l * r)
	case lexer.Slash:
		return ast.NewNumberValue(l / r)
	case lexer.Greater:
		return ast.NewBooleanValue(l > r)
	case lexer.GreaterEqual:
		return ast.NewBooleanValue(l >= r)
	case lexer.Less:
		return ast.NewBooleanValue(l < r)
	case lexer.LessEqual:
		return ast.NewBooleanValue(l <= r)
	default:
		panic(fmt.Sprintf("unsupported numeric operator: %v", op))
	}
}
