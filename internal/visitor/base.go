package visitor

import "github.com/dhananjay8/ast-generator/internal/ast"

// BaseVisitor provides a default implementation of all visitor methods.
// Concrete visitors can embed this and override only the methods they need.
type BaseVisitor struct{}

// VisitProgram visits a Program node.
func (v *BaseVisitor) VisitProgram(node *ast.Program) error {
	for _, stmt := range node.Statements {
		if err := WalkStatement(stmt, v); err != nil {
			return err
		}
	}
	return nil
}

// VisitIdentifier visits an Identifier node.
func (v *BaseVisitor) VisitIdentifier(node *ast.Identifier) error {
	return nil
}

// VisitNumberLiteral visits a NumberLiteral node.
func (v *BaseVisitor) VisitNumberLiteral(node *ast.NumberLiteral) error {
	return nil
}

// VisitStringLiteral visits a StringLiteral node.
func (v *BaseVisitor) VisitStringLiteral(node *ast.StringLiteral) error {
	return nil
}

// VisitBooleanLiteral visits a BooleanLiteral node.
func (v *BaseVisitor) VisitBooleanLiteral(node *ast.BooleanLiteral) error {
	return nil
}

// VisitBinaryExpression visits a BinaryExpression node.
func (v *BaseVisitor) VisitBinaryExpression(node *ast.BinaryExpression) error {
	if err := WalkExpression(node.Left, v); err != nil {
		return err
	}
	return WalkExpression(node.Right, v)
}

// VisitUnaryExpression visits a UnaryExpression node.
func (v *BaseVisitor) VisitUnaryExpression(node *ast.UnaryExpression) error {
	return WalkExpression(node.Right, v)
}

// VisitCallExpression visits a CallExpression node.
func (v *BaseVisitor) VisitCallExpression(node *ast.CallExpression) error {
	if err := WalkExpression(node.Function, v); err != nil {
		return err
	}
	for _, arg := range node.Arguments {
		if err := WalkExpression(arg, v); err != nil {
			return err
		}
	}
	return nil
}

// VisitLetStatement visits a LetStatement node.
func (v *BaseVisitor) VisitLetStatement(node *ast.LetStatement) error {
	if node.Value != nil {
		return WalkExpression(node.Value, v)
	}
	return nil
}

// VisitReturnStatement visits a ReturnStatement node.
func (v *BaseVisitor) VisitReturnStatement(node *ast.ReturnStatement) error {
	if node.Value != nil {
		return WalkExpression(node.Value, v)
	}
	return nil
}

// VisitExpressionStatement visits an ExpressionStatement node.
func (v *BaseVisitor) VisitExpressionStatement(node *ast.ExpressionStatement) error {
	return WalkExpression(node.Expression, v)
}

// VisitBlockStatement visits a BlockStatement node.
func (v *BaseVisitor) VisitBlockStatement(node *ast.BlockStatement) error {
	for _, stmt := range node.Statements {
		if err := WalkStatement(stmt, v); err != nil {
			return err
		}
	}
	return nil
}

// VisitIfStatement visits an IfStatement node.
func (v *BaseVisitor) VisitIfStatement(node *ast.IfStatement) error {
	if err := WalkExpression(node.Condition, v); err != nil {
		return err
	}
	if err := WalkStatement(node.Consequence, v); err != nil {
		return err
	}
	if node.Alternative != nil {
		return WalkStatement(node.Alternative, v)
	}
	return nil
}

// VisitFunctionDeclaration visits a FunctionDeclaration node.
func (v *BaseVisitor) VisitFunctionDeclaration(node *ast.FunctionDeclaration) error {
	return WalkStatement(node.Body, v)
}
