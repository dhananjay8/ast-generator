package ast

import (
	"encoding/json"
	"strings"

	"github.com/dhananjay8/ast-generator/internal/errors"
)

// BinaryExpression represents a binary expression (e.g., a + b).
type BinaryExpression struct {
	Left     Expression
	Operator string // +, -, *, /, ==, !=, <, >, <=, >=
	Right    Expression
	Pos      errors.Position
}

// expressionNode implements Expression.
func (be *BinaryExpression) expressionNode() {}

// TokenLiteral implements Node.
func (be *BinaryExpression) TokenLiteral() string { return be.Operator }

// Position implements Node.
func (be *BinaryExpression) Position() errors.Position { return be.Pos }

// String implements Node.
func (be *BinaryExpression) String() string {
	return "(" + be.Left.String() + " " + be.Operator + " " + be.Right.String() + ")"
}

// MarshalJSON implements custom JSON marshaling for BinaryExpression.
func (be *BinaryExpression) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]interface{}{
		"type":     "BinaryExpression",
		"operator": be.Operator,
		"left":     be.Left,
		"right":    be.Right,
		"pos":      be.Pos,
	})
}

// UnaryExpression represents a unary expression (e.g., -a, !b).
type UnaryExpression struct {
	Operator string // -, !
	Right    Expression
	Pos      errors.Position
}

// expressionNode implements Expression.
func (ue *UnaryExpression) expressionNode() {}

// TokenLiteral implements Node.
func (ue *UnaryExpression) TokenLiteral() string { return ue.Operator }

// Position implements Node.
func (ue *UnaryExpression) Position() errors.Position { return ue.Pos }

// String implements Node.
func (ue *UnaryExpression) String() string {
	return "(" + ue.Operator + ue.Right.String() + ")"
}

// MarshalJSON implements custom JSON marshaling for UnaryExpression.
func (ue *UnaryExpression) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]interface{}{
		"type":     "UnaryExpression",
		"operator": ue.Operator,
		"argument": ue.Right,
		"pos":      ue.Pos,
	})
}

// CallExpression represents a function call expression.
type CallExpression struct {
	Function  Expression   // Identifier or FunctionExpression
	Arguments []Expression
	Pos       errors.Position
}

// expressionNode implements Expression.
func (ce *CallExpression) expressionNode() {}

// TokenLiteral implements Node.
func (ce *CallExpression) TokenLiteral() string { return "(" }

// Position implements Node.
func (ce *CallExpression) Position() errors.Position { return ce.Pos }

// String implements Node.
func (ce *CallExpression) String() string {
	var args []string
	for _, a := range ce.Arguments {
		args = append(args, a.String())
	}
	return ce.Function.String() + "(" + strings.Join(args, ", ") + ")"
}

// MarshalJSON implements custom JSON marshaling for CallExpression.
func (ce *CallExpression) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]interface{}{
		"type":      "CallExpression",
		"callee":    ce.Function,
		"arguments": ce.Arguments,
		"pos":       ce.Pos,
	})
}
