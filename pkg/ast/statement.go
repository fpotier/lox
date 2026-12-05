package ast

import "github.com/fpotier/lox/pkg/lexer"

type BlockStatement struct {
	Statements []Statement
}

func (BlockStatement) statementNode() {}

func NewBlockStatement(statements []Statement) *BlockStatement {
	return &BlockStatement{
		Statements: statements,
	}
}

type ClassStatement struct {
	Name       lexer.Token
	Superclass *VariableExpression
	Methods    []*FunctionStatement
}

func (ClassStatement) statementNode() {}

func NewClassStatement(
	name lexer.Token,
	superclass *VariableExpression,
	methods []*FunctionStatement,
) *ClassStatement {
	return &ClassStatement{
		Name:       name,
		Superclass: superclass,
		Methods:    methods,
	}
}

type ExpressionStatement struct {
	Expression Expression
}

func (ExpressionStatement) statementNode() {}

func NewExpressionStatement(expression Expression) *ExpressionStatement {
	return &ExpressionStatement{Expression: expression}
}

type FunctionStatement struct {
	Name       lexer.Token
	Parameters []lexer.Token
	Body       []Statement
}

func (FunctionStatement) statementNode() {}

func NewFunctionStatement(
	name lexer.Token,
	parameters []lexer.Token,
	body []Statement,
) *FunctionStatement {
	return &FunctionStatement{
		Name:       name,
		Parameters: parameters,
		Body:       body,
	}
}

type IfStatement struct {
	Condition Expression
	ThenCode  Statement
	ElseCode  Statement
}

func (IfStatement) statementNode() {}

func NewIfStatment(condition Expression, thenCode Statement, elseCode Statement) *IfStatement {
	return &IfStatement{
		Condition: condition,
		ThenCode:  thenCode,
		ElseCode:  elseCode,
	}
}

type PrintStatement struct {
	Expression Expression
}

func (PrintStatement) statementNode() {}

func NewPrintStatement(expression Expression) *PrintStatement {
	return &PrintStatement{Expression: expression}
}

type ReturnStatement struct {
	Keyword lexer.Token
	Value   Expression
}

func (ReturnStatement) statementNode() {}

func NewReturnStatement(keyword lexer.Token, value Expression) *ReturnStatement {
	return &ReturnStatement{
		Keyword: keyword,
		Value:   value,
	}
}

type VariableStatement struct {
	Name        lexer.Token
	Initializer Expression
}

func (VariableStatement) statementNode() {}

func NewVariableStatement(name lexer.Token, initializer Expression) *VariableStatement {
	return &VariableStatement{
		Name:        name,
		Initializer: initializer,
	}
}

type WhileStatement struct {
	Condition Expression
	Body      Statement
}

func (WhileStatement) statementNode() {}

func NewWhileStatement(condition Expression, body Statement) *WhileStatement {
	return &WhileStatement{
		Condition: condition,
		Body:      body,
	}
}
