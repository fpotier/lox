package ast

type Node any

type Expression interface {
	Node
	expressionNode()
}

type Statement interface {
	Node
	statementNode()
}
