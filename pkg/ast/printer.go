package ast

import (
	"fmt"
	"io"
	"strings"
)

const DefaultTabSize = 2

type Printer struct {
	output          io.Writer
	identationLevel uint
	tabSize         uint
}

func NewAstPrinter(outputStream io.Writer, tabSize uint) Printer {
	return Printer{
		output:          outputStream,
		identationLevel: 0,
		tabSize:         tabSize,
	}
}

func (astPrinter *Printer) Dump(statements []Statement) {
	for _, statement := range statements {
		astPrinter.printStatement(statement)
	}
}

func (astPrinter *Printer) printStatement(statement Statement) {
	switch v := statement.(type) {
	case *BlockStatement:
		astPrinter.printBlockStatement(v)
	case *ClassStatement:
		astPrinter.printClassStatement(v)
	case *ExpressionStatement:
		astPrinter.printExpressionStatement(v)
	case *FunctionStatement:
		astPrinter.printFunctionStatement(v)
	case *IfStatement:
		astPrinter.printIfStatement(v)
	case *PrintStatement:
		astPrinter.printPrintStatement(v)
	case *ReturnStatement:
		astPrinter.printReturnStatement(v)
	case *VariableStatement:
		astPrinter.printVariableStatement(v)
	case *WhileStatement:
		astPrinter.printWhileStatement(v)
	case nil:
		panic("unexpected nil")
	default:
		panic(fmt.Sprintf("unexpected ast.Statement: %#v", v))
	}
}

func (astPrinter *Printer) printExpression(expression Expression) {
	switch v := expression.(type) {
	case *AssignmentExpression:
		astPrinter.printAssignmentExpression(v)
	case *BinaryExpression:
		astPrinter.printBinaryExpression(v)
	case *CallExpression:
		astPrinter.printCallExpression(v)
	case *GetExpression:
		astPrinter.printGetExpression(v)
	case *GroupingExpression:
		astPrinter.printGroupingExpression(v)
	case *LiteralExpression:
		astPrinter.printLiteralExpression(v)
	case *LogicalExpression:
		astPrinter.printLogicalExpression(v)
	case *SetExpression:
		astPrinter.printSetExpression(v)
	case *SuperExpression:
		astPrinter.printSuperExpression(v)
	case *ThisExpression:
		astPrinter.printThisExpression(v)
	case *UnaryExpression:
		astPrinter.printUnaryExpression(v)
	case *VariableExpression:
		astPrinter.printVariableExpression(v)
	case nil:
		panic("unexpected nil")
	default:
		panic(fmt.Sprintf("unexpected ast.Expression: %#v", v))
	}
}

func (astPrinter *Printer) printAssignmentExpression(assignementExpression *AssignmentExpression) {
	astPrinter.write("AssignmentExpression")
	astPrinter.identationLevel++

	astPrinter.write("identifier: " + assignementExpression.Name.Lexeme)

	if assignementExpression.Value != nil {
		astPrinter.write("value: ")
		astPrinter.identationLevel++
		astPrinter.printExpression(assignementExpression.Value)
		astPrinter.identationLevel--
	}

	astPrinter.identationLevel--
}

func (astPrinter *Printer) printBinaryExpression(binaryExpression *BinaryExpression) {
	astPrinter.write("BinaryExpression")
	astPrinter.identationLevel++

	astPrinter.write("operator: " + binaryExpression.Operator.Lexeme)

	astPrinter.write("left_operand: ")
	astPrinter.identationLevel++
	astPrinter.printExpression(binaryExpression.LHS)
	astPrinter.identationLevel--

	astPrinter.write("right_operand: ")
	astPrinter.identationLevel++
	astPrinter.printExpression(binaryExpression.RHS)
	astPrinter.identationLevel--

	astPrinter.identationLevel--
}

func (astPrinter *Printer) printCallExpression(callExpression *CallExpression) {
	astPrinter.write("CallExpression")
	astPrinter.identationLevel++

	astPrinter.write("callee: ")
	astPrinter.identationLevel++
	astPrinter.printExpression(callExpression.Callee)
	astPrinter.identationLevel--

	if len(callExpression.Args) > 0 {
		astPrinter.writeExpression("arguments", callExpression.Args)
	}

	astPrinter.identationLevel--
}

func (astPrinter *Printer) printGetExpression(getExpression *GetExpression) {
	astPrinter.write("GetExpression")
	astPrinter.identationLevel++

	astPrinter.write("object:")
	astPrinter.identationLevel++
	astPrinter.printExpression(getExpression.Object)
	astPrinter.identationLevel--

	astPrinter.write("property: " + getExpression.Name.Lexeme)

	astPrinter.identationLevel--
}

func (astPrinter *Printer) printGroupingExpression(groupingExpression *GroupingExpression) {
	astPrinter.write("GroupingExpression")
	astPrinter.identationLevel++

	astPrinter.write("expression")
	astPrinter.identationLevel++
	astPrinter.printExpression(groupingExpression.Expr)
	astPrinter.identationLevel--

	astPrinter.identationLevel--
}

func (astPrinter *Printer) printLiteralExpression(literalExpression *LiteralExpression) {
	astPrinter.write("LiteralExpression")
	astPrinter.identationLevel++
	astPrinter.write("value: " + literalExpression.value.String())
	astPrinter.identationLevel--
}

func (astPrinter *Printer) printLogicalExpression(logicalExpression *LogicalExpression) {
	astPrinter.write("LogicalExpression")
	astPrinter.identationLevel++

	astPrinter.write("operator: " + logicalExpression.Operator.Lexeme)

	astPrinter.write("left_operand: ")
	astPrinter.identationLevel++
	astPrinter.printExpression(logicalExpression.LHS)
	astPrinter.identationLevel--

	astPrinter.write("right_operand: ")
	astPrinter.identationLevel++
	astPrinter.printExpression(logicalExpression.RHS)
	astPrinter.identationLevel--

	astPrinter.identationLevel--
}

func (astPrinter *Printer) printSetExpression(setExpression *SetExpression) {
	astPrinter.write("SetExpression")
	astPrinter.identationLevel++

	astPrinter.write("object:")
	astPrinter.identationLevel++
	astPrinter.printExpression(setExpression.Object)
	astPrinter.identationLevel--

	astPrinter.write("property: " + setExpression.Name.Lexeme)

	astPrinter.write("value:")
	astPrinter.identationLevel++
	astPrinter.printExpression(setExpression.Value)
	astPrinter.identationLevel--

	astPrinter.identationLevel--
}

func (astPrinter *Printer) printSuperExpression(superExpression *SuperExpression) {
	astPrinter.write("SuperExpression")
	astPrinter.identationLevel++
	astPrinter.write("method: " + superExpression.Method.Lexeme)
	astPrinter.identationLevel--
}

func (astPrinter *Printer) printThisExpression(_ *ThisExpression) {
	astPrinter.write("ThisExpression")
}

func (astPrinter *Printer) printUnaryExpression(unaryExpression *UnaryExpression) {
	astPrinter.write("UnaryExpression")
	astPrinter.identationLevel++

	astPrinter.write("operator: " + unaryExpression.Operator.Lexeme)

	astPrinter.write("operand: ")
	astPrinter.identationLevel++
	astPrinter.printExpression(unaryExpression.RHS)
	astPrinter.identationLevel--

	astPrinter.identationLevel--
}

func (astPrinter *Printer) printVariableExpression(variableExpression *VariableExpression) {
	astPrinter.write("VariableExpression")
	astPrinter.identationLevel++
	astPrinter.write("name: " + variableExpression.Name.Lexeme)
	astPrinter.identationLevel--
}

func (astPrinter *Printer) printBlockStatement(blockStatement *BlockStatement) {
	astPrinter.write("BlockStatement")
	astPrinter.identationLevel++

	astPrinter.writeStatements("statements", blockStatement.Statements)

	astPrinter.identationLevel--
}

func (astPrinter *Printer) printClassStatement(classStatement *ClassStatement) {
	astPrinter.write("ClassStatement")
	astPrinter.identationLevel++

	astPrinter.write("name: " + classStatement.Name.Lexeme)
	if classStatement.Superclass != nil {
		astPrinter.write("superclass:")
		astPrinter.identationLevel++
		astPrinter.printExpression(classStatement.Superclass)
		astPrinter.identationLevel--
	}

	if len(classStatement.Methods) > 0 {
		// FIXME: why are we using pointers?
		// astPrinter.writeStatements("methods", classStatement.Methods)
		astPrinter.write("methods:")
		astPrinter.identationLevel++
		for i, method := range classStatement.Methods {
			astPrinter.identationLevel++
			astPrinter.write(fmt.Sprintf("%d: ", i))

			astPrinter.identationLevel++
			astPrinter.printStatement(method)
			astPrinter.identationLevel--

			astPrinter.identationLevel--
		}
		astPrinter.identationLevel--
	}

	astPrinter.identationLevel--
}

func (astPrinter *Printer) printExpressionStatement(expressionStatement *ExpressionStatement) {
	astPrinter.write("ExpressionStatement")
	astPrinter.identationLevel++

	astPrinter.write("expression:")
	astPrinter.identationLevel++
	astPrinter.printExpression(expressionStatement.Expression)
	astPrinter.identationLevel--

	astPrinter.identationLevel--
}

func (astPrinter *Printer) printFunctionStatement(functionStatement *FunctionStatement) {
	astPrinter.write("FunctionStatement")
	astPrinter.identationLevel++

	astPrinter.write("name: " + functionStatement.Name.Lexeme)

	if len(functionStatement.Parameters) > 0 {
		for i, parameter := range functionStatement.Parameters {
			astPrinter.identationLevel++
			astPrinter.write(fmt.Sprintf("%d: %s", i, parameter.Lexeme))
			astPrinter.identationLevel--
		}
	}

	astPrinter.writeStatements("body", functionStatement.Body)

	astPrinter.identationLevel--
}

func (astPrinter *Printer) printIfStatement(ifStatement *IfStatement) {
	astPrinter.write("IfStatement")
	astPrinter.identationLevel++

	astPrinter.write("condition:")
	astPrinter.identationLevel++
	astPrinter.printExpression(ifStatement.Condition)
	astPrinter.identationLevel--

	astPrinter.write("then:")
	astPrinter.identationLevel++
	astPrinter.printStatement(ifStatement.ThenCode)
	astPrinter.identationLevel--

	if ifStatement.ElseCode != nil {
		astPrinter.write("else:")
		astPrinter.identationLevel++
		astPrinter.printStatement(ifStatement.ElseCode)
		astPrinter.identationLevel--
	}

	astPrinter.identationLevel--
}

func (astPrinter *Printer) printPrintStatement(printStatement *PrintStatement) {
	astPrinter.write("PrintStatement")
	astPrinter.identationLevel++

	astPrinter.write("value:")
	astPrinter.identationLevel++
	astPrinter.printExpression(printStatement.Expression)
	astPrinter.identationLevel--

	astPrinter.identationLevel--
}

func (astPrinter *Printer) printReturnStatement(returnStatement *ReturnStatement) {
	astPrinter.write("ReturnStatement")
	astPrinter.identationLevel++

	if returnStatement.Value != nil {
		astPrinter.write("value:")
		astPrinter.identationLevel++
		astPrinter.printExpression(returnStatement.Value)
		astPrinter.identationLevel--
	}

	astPrinter.identationLevel--
}

func (astPrinter *Printer) printVariableStatement(variableStatement *VariableStatement) {
	astPrinter.write("VariableStatement")
	astPrinter.identationLevel++

	astPrinter.write("name: " + variableStatement.Name.Lexeme)

	if variableStatement.Initializer != nil {
		astPrinter.write("initializer: ")
		astPrinter.identationLevel++
		astPrinter.printExpression(variableStatement.Initializer)
		astPrinter.identationLevel--
	}

	astPrinter.identationLevel--
}

func (astPrinter *Printer) printWhileStatement(whileStatement *WhileStatement) {
	astPrinter.write("WhileStatement")
	astPrinter.identationLevel++

	astPrinter.write("condition:")
	astPrinter.identationLevel++
	astPrinter.printExpression(whileStatement.Condition)
	astPrinter.identationLevel--

	astPrinter.write("body:")
	astPrinter.identationLevel++
	astPrinter.printStatement(whileStatement.Body)
	astPrinter.identationLevel--

	astPrinter.identationLevel--
}

func (astPrinter *Printer) write(value string) {
	fmt.Fprintf(astPrinter.output,
		"%s%s\n",
		strings.Repeat(" ", int(astPrinter.identationLevel*astPrinter.tabSize)),
		value,
	)
}

func (astPrinter *Printer) writeStatements(name string, statements []Statement) {
	astPrinter.write(name + ": ")
	for i, statement := range statements {
		astPrinter.identationLevel++
		astPrinter.write(fmt.Sprintf("%d: ", i))

		astPrinter.identationLevel++
		astPrinter.printStatement(statement)
		astPrinter.identationLevel--

		astPrinter.identationLevel--
	}
}

func (astPrinter *Printer) writeExpression(name string, expressions []Expression) {
	astPrinter.write(name + ": ")
	for i, expression := range expressions {
		astPrinter.identationLevel++
		astPrinter.write(fmt.Sprintf("%d: ", i))

		astPrinter.identationLevel++
		astPrinter.printExpression(expression)
		astPrinter.identationLevel--

		astPrinter.identationLevel--
	}
}
