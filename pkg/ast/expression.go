package ast

import "github.com/fpotier/lox/pkg/lexer"

type AssignmentExpression struct {
	Name  lexer.Token
	Value Expression
}

func (AssignmentExpression) expressionNode() {}

func NewAssignmentExpression(name lexer.Token, value Expression) *AssignmentExpression {
	return &AssignmentExpression{
		Name:  name,
		Value: value,
	}
}

type BinaryExpression struct {
	LHS      Expression
	Operator lexer.Token
	RHS      Expression
}

func (BinaryExpression) expressionNode() {}

func NewBinaryExpression(lhs Expression, operator lexer.Token, rhs Expression) *BinaryExpression {
	return &BinaryExpression{
		LHS:      lhs,
		Operator: operator,
		RHS:      rhs,
	}
}

type CallExpression struct {
	Callee   Expression
	Position lexer.Token
	Args     []Expression
}

func (CallExpression) expressionNode() {}

func NewCallExpression(callee Expression, position lexer.Token, args []Expression) *CallExpression {
	return &CallExpression{
		Callee:   callee,
		Position: position,
		Args:     args,
	}
}

type GetExpression struct {
	Object Expression
	Name   lexer.Token
}

func (GetExpression) expressionNode() {}

func NewGetExpression(object Expression, name lexer.Token) *GetExpression {
	return &GetExpression{Object: object, Name: name}
}

type GroupingExpression struct {
	Expr Expression
}

func (GroupingExpression) expressionNode() {}

func NewGroupingExpression(expr Expression) *GroupingExpression {
	return &GroupingExpression{
		Expr: expr,
	}
}

type LiteralExpression struct{ value LoxValue }

func (LiteralExpression) expressionNode()      {}
func (e LiteralExpression) LoxValue() LoxValue { return e.value }

func NewLiteralExpression(value LoxValue) *LiteralExpression {
	return &LiteralExpression{
		value: value,
	}
}

type LogicalExpression struct {
	LHS      Expression
	Operator lexer.Token
	RHS      Expression
}

func (LogicalExpression) expressionNode() {}

func NewLogicalExpression(lhs Expression, operator lexer.Token, rhs Expression) *LogicalExpression {
	return &LogicalExpression{
		LHS:      lhs,
		Operator: operator,
		RHS:      rhs,
	}
}

type SetExpression struct {
	Object Expression
	Name   lexer.Token
	Value  Expression
}

func (SetExpression) expressionNode() {}

func NewSetExpression(object Expression, name lexer.Token, value Expression) *SetExpression {
	return &SetExpression{
		Object: object,
		Name:   name,
		Value:  value,
	}
}

type SuperExpression struct {
	Keyword lexer.Token
	Method  lexer.Token
}

func (SuperExpression) expressionNode() {}

func NewSuperExpression(keyword lexer.Token, method lexer.Token) *SuperExpression {
	return &SuperExpression{Keyword: keyword, Method: method}
}

type ThisExpression struct {
	Keyword lexer.Token
}

func (ThisExpression) expressionNode() {}

func NewThisExpression(keyword lexer.Token) *ThisExpression {
	return &ThisExpression{Keyword: keyword}
}

type UnaryExpression struct {
	Operator lexer.Token
	RHS      Expression
}

func (UnaryExpression) expressionNode() {}

func NewUnaryExpression(operator lexer.Token, rhs Expression) *UnaryExpression {
	return &UnaryExpression{
		Operator: operator,
		RHS:      rhs,
	}
}

type VariableExpression struct{ Name lexer.Token }

func (VariableExpression) expressionNode() {}

func NewVariableExpression(name lexer.Token) *VariableExpression {
	return &VariableExpression{Name: name}
}
