package visitor

import "github.com/dhananjay8/ast-generator/internal/ast"

// Visitor defines the interface for traversing the AST.
// Each Visit* method corresponds to an AST node type.
// This design allows extension for LLVM IR generation without modifying AST nodes.
type Visitor interface {
	VisitProgram(*ast.Program) error
	VisitIdentifier(*ast.Identifier) error
	VisitNumberLiteral(*ast.NumberLiteral) error
	VisitStringLiteral(*ast.StringLiteral) error
	VisitBooleanLiteral(*ast.BooleanLiteral) error
	VisitBinaryExpression(*ast.BinaryExpression) error
	VisitUnaryExpression(*ast.UnaryExpression) error
	VisitCallExpression(*ast.CallExpression) error
	VisitLetStatement(*ast.LetStatement) error
	VisitReturnStatement(*ast.ReturnStatement) error
	VisitExpressionStatement(*ast.ExpressionStatement) error
	VisitBlockStatement(*ast.BlockStatement) error
	VisitIfStatement(*ast.IfStatement) error
	VisitFunctionDeclaration(*ast.FunctionDeclaration) error
}

// Walk traverses an AST node using the provided visitor.
func Walk(node ast.Node, v Visitor) error {
	switch n := node.(type) {
	case *ast.Program:
		return v.VisitProgram(n)
	case *ast.Identifier:
		return v.VisitIdentifier(n)
	case *ast.NumberLiteral:
		return v.VisitNumberLiteral(n)
	case *ast.StringLiteral:
		return v.VisitStringLiteral(n)
	case *ast.BooleanLiteral:
		return v.VisitBooleanLiteral(n)
	case *ast.BinaryExpression:
		return v.VisitBinaryExpression(n)
	case *ast.UnaryExpression:
		return v.VisitUnaryExpression(n)
	case *ast.CallExpression:
		return v.VisitCallExpression(n)
	case *ast.LetStatement:
		return v.VisitLetStatement(n)
	case *ast.ReturnStatement:
		return v.VisitReturnStatement(n)
	case *ast.ExpressionStatement:
		return v.VisitExpressionStatement(n)
	case *ast.BlockStatement:
		return v.VisitBlockStatement(n)
	case *ast.IfStatement:
		return v.VisitIfStatement(n)
	case *ast.FunctionDeclaration:
		return v.VisitFunctionDeclaration(n)
	default:
		return nil
	}
}

// WalkStatement traverses a statement node.
func WalkStatement(stmt ast.Statement, v Visitor) error {
	return Walk(stmt, v)
}

// WalkExpression traverses an expression node.
func WalkExpression(expr ast.Expression, v Visitor) error {
	return Walk(expr, v)
}
