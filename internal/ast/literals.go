package ast

import (
	"encoding/json"
	"strings"

	"github.com/dhananjay8/ast-generator/internal/errors"
)

// Program represents the root node of the AST.
type Program struct {
	Statements []Statement
	Pos        errors.Position
}

// TokenLiteral implements Node.
func (p *Program) TokenLiteral() string { return "" }

// Position implements Node.
func (p *Program) Position() errors.Position { return p.Pos }

// String implements Node.
func (p *Program) String() string {
	var out strings.Builder
	for _, s := range p.Statements {
		out.WriteString(s.String())
	}
	return out.String()
}

// MarshalJSON implements custom JSON marshaling for Program.
func (p *Program) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]interface{}{
		"type":       "Program",
		"statements": p.Statements,
	})
}

// Identifier represents an identifier.
type Identifier struct {
	Token   string // The token literal
	Value   string // The identifier name
	Pos     errors.Position
}

// expressionNode implements Expression.
func (i *Identifier) expressionNode() {}

// TokenLiteral implements Node.
func (i *Identifier) TokenLiteral() string { return i.Token }

// Position implements Node.
func (i *Identifier) Position() errors.Position { return i.Pos }

// String implements Node.
func (i *Identifier) String() string { return i.Value }

// MarshalJSON implements custom JSON marshaling for Identifier.
func (i *Identifier) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]interface{}{
		"type":  "Identifier",
		"name":  i.Value,
		"pos":   i.Pos,
	})
}

// NumberLiteral represents a numeric literal.
type NumberLiteral struct {
	Token string // The token literal
	Value string // The numeric value as string
	Pos   errors.Position
}

// expressionNode implements Expression.
func (nl *NumberLiteral) expressionNode() {}

// TokenLiteral implements Node.
func (nl *NumberLiteral) TokenLiteral() string { return nl.Token }

// Position implements Node.
func (nl *NumberLiteral) Position() errors.Position { return nl.Pos }

// String implements Node.
func (nl *NumberLiteral) String() string { return nl.Value }

// MarshalJSON implements custom JSON marshaling for NumberLiteral.
func (nl *NumberLiteral) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]interface{}{
		"type":  "NumberLiteral",
		"value": nl.Value,
		"pos":   nl.Pos,
	})
}

// StringLiteral represents a string literal.
type StringLiteral struct {
	Token string // The token literal
	Value string // The string value
	Pos   errors.Position
}

// expressionNode implements Expression.
func (sl *StringLiteral) expressionNode() {}

// TokenLiteral implements Node.
func (sl *StringLiteral) TokenLiteral() string { return sl.Token }

// Position implements Node.
func (sl *StringLiteral) Position() errors.Position { return sl.Pos }

// String implements Node.
func (sl *StringLiteral) String() string { return `"` + sl.Value + `"` }

// MarshalJSON implements custom JSON marshaling for StringLiteral.
func (sl *StringLiteral) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]interface{}{
		"type":  "StringLiteral",
		"value": sl.Value,
		"pos":   sl.Pos,
	})
}

// BooleanLiteral represents a boolean literal.
type BooleanLiteral struct {
	Token string // The token literal
	Value bool   // The boolean value
	Pos   errors.Position
}

// expressionNode implements Expression.
func (bl *BooleanLiteral) expressionNode() {}

// TokenLiteral implements Node.
func (bl *BooleanLiteral) TokenLiteral() string { return bl.Token }

// Position implements Node.
func (bl *BooleanLiteral) Position() errors.Position { return bl.Pos }

// String implements Node.
func (bl *BooleanLiteral) String() string { return bl.Token }

// MarshalJSON implements custom JSON marshaling for BooleanLiteral.
func (bl *BooleanLiteral) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]interface{}{
		"type":  "BooleanLiteral",
		"value": bl.Value,
		"pos":   bl.Pos,
	})
}
