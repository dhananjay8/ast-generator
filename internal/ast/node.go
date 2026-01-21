package ast

import "github.com/dhananjay8/ast-generator/internal/errors"

// Node is the base interface for all AST nodes.
type Node interface {
	// TokenLiteral returns the literal value of the token.
	TokenLiteral() string
	// Position returns the position of the node in source code.
	Position() errors.Position
	// String returns a string representation of the node.
	String() string
}

// Statement represents a statement node.
type Statement interface {
	Node
	statementNode()
}

// Expression represents an expression node.
type Expression interface {
	Node
	expressionNode()
}
