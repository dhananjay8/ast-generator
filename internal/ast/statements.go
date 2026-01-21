package ast

import (
	"encoding/json"
	"strings"

	"github.com/dhananjay8/ast-generator/internal/errors"
)

// LetStatement represents a variable declaration.
type LetStatement struct {
	Name  *Identifier
	Value Expression
	Pos   errors.Position
}

// statementNode implements Statement.
func (ls *LetStatement) statementNode() {}

// TokenLiteral implements Node.
func (ls *LetStatement) TokenLiteral() string { return "let" }

// Position implements Node.
func (ls *LetStatement) Position() errors.Position { return ls.Pos }

// String implements Node.
func (ls *LetStatement) String() string {
	var out strings.Builder
	out.WriteString("let ")
	out.WriteString(ls.Name.String())
	out.WriteString(" = ")
	if ls.Value != nil {
		out.WriteString(ls.Value.String())
	}
	out.WriteString(";")
	return out.String()
}

// MarshalJSON implements custom JSON marshaling for LetStatement.
func (ls *LetStatement) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]interface{}{
		"type":  "VariableDeclaration",
		"name":  ls.Name,
		"value": ls.Value,
		"pos":   ls.Pos,
	})
}

// ReturnStatement represents a return statement.
type ReturnStatement struct {
	Value Expression
	Pos   errors.Position
}

// statementNode implements Statement.
func (rs *ReturnStatement) statementNode() {}

// TokenLiteral implements Node.
func (rs *ReturnStatement) TokenLiteral() string { return "return" }

// Position implements Node.
func (rs *ReturnStatement) Position() errors.Position { return rs.Pos }

// String implements Node.
func (rs *ReturnStatement) String() string {
	var out strings.Builder
	out.WriteString("return")
	if rs.Value != nil {
		out.WriteString(" ")
		out.WriteString(rs.Value.String())
	}
	out.WriteString(";")
	return out.String()
}

// MarshalJSON implements custom JSON marshaling for ReturnStatement.
func (rs *ReturnStatement) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]interface{}{
		"type":     "ReturnStatement",
		"argument": rs.Value,
		"pos":      rs.Pos,
	})
}

// ExpressionStatement represents an expression used as a statement.
type ExpressionStatement struct {
	Expression Expression
	Pos        errors.Position
}

// statementNode implements Statement.
func (es *ExpressionStatement) statementNode() {}

// TokenLiteral implements Node.
func (es *ExpressionStatement) TokenLiteral() string {
	return es.Expression.TokenLiteral()
}

// Position implements Node.
func (es *ExpressionStatement) Position() errors.Position { return es.Pos }

// String implements Node.
func (es *ExpressionStatement) String() string {
	return es.Expression.String() + ";"
}

// MarshalJSON implements custom JSON marshaling for ExpressionStatement.
func (es *ExpressionStatement) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]interface{}{
		"type":       "ExpressionStatement",
		"expression": es.Expression,
		"pos":        es.Pos,
	})
}

// BlockStatement represents a block of statements.
type BlockStatement struct {
	Statements []Statement
	Pos        errors.Position
}

// statementNode implements Statement.
func (bs *BlockStatement) statementNode() {}

// TokenLiteral implements Node.
func (bs *BlockStatement) TokenLiteral() string { return "{" }

// Position implements Node.
func (bs *BlockStatement) Position() errors.Position { return bs.Pos }

// String implements Node.
func (bs *BlockStatement) String() string {
	var out strings.Builder
	out.WriteString("{ ")
	for _, s := range bs.Statements {
		out.WriteString(s.String())
		out.WriteString(" ")
	}
	out.WriteString("}")
	return out.String()
}

// MarshalJSON implements custom JSON marshaling for BlockStatement.
func (bs *BlockStatement) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]interface{}{
		"type": "BlockStatement",
		"body": bs.Statements,
		"pos":  bs.Pos,
	})
}

// IfStatement represents an if/else statement.
type IfStatement struct {
	Condition   Expression
	Consequence *BlockStatement
	Alternative *BlockStatement // can be nil
	Pos         errors.Position
}

// statementNode implements Statement.
func (is *IfStatement) statementNode() {}

// TokenLiteral implements Node.
func (is *IfStatement) TokenLiteral() string { return "if" }

// Position implements Node.
func (is *IfStatement) Position() errors.Position { return is.Pos }

// String implements Node.
func (is *IfStatement) String() string {
	var out strings.Builder
	out.WriteString("if ")
	out.WriteString(is.Condition.String())
	out.WriteString(" ")
	out.WriteString(is.Consequence.String())
	if is.Alternative != nil {
		out.WriteString(" else ")
		out.WriteString(is.Alternative.String())
	}
	return out.String()
}

// MarshalJSON implements custom JSON marshaling for IfStatement.
func (is *IfStatement) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]interface{}{
		"type":       "IfStatement",
		"test":       is.Condition,
		"consequent": is.Consequence,
		"alternate":  is.Alternative,
		"pos":        is.Pos,
	})
}

// FunctionDeclaration represents a function declaration.
type FunctionDeclaration struct {
	Name       *Identifier
	Parameters []*Identifier
	Body       *BlockStatement
	Pos        errors.Position
}

// statementNode implements Statement.
func (fd *FunctionDeclaration) statementNode() {}

// TokenLiteral implements Node.
func (fd *FunctionDeclaration) TokenLiteral() string { return "fn" }

// Position implements Node.
func (fd *FunctionDeclaration) Position() errors.Position { return fd.Pos }

// String implements Node.
func (fd *FunctionDeclaration) String() string {
	var out strings.Builder
	out.WriteString("fn ")
	out.WriteString(fd.Name.String())
	out.WriteString("(")
	var params []string
	for _, p := range fd.Parameters {
		params = append(params, p.String())
	}
	out.WriteString(strings.Join(params, ", "))
	out.WriteString(") ")
	out.WriteString(fd.Body.String())
	return out.String()
}

// MarshalJSON implements custom JSON marshaling for FunctionDeclaration.
func (fd *FunctionDeclaration) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]interface{}{
		"type":   "FunctionDeclaration",
		"id":     fd.Name,
		"params": fd.Parameters,
		"body":   fd.Body,
		"pos":    fd.Pos,
	})
}
