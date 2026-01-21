package parser

import (
	"fmt"
	"strconv"

	"github.com/dhananjay8/ast-generator/internal/ast"
	"github.com/dhananjay8/ast-generator/internal/errors"
	"github.com/dhananjay8/ast-generator/internal/lexer"
)

// Parser implements a recursive descent parser.
type Parser struct {
	lexer     *lexer.Lexer
	curToken  lexer.Token
	peekToken lexer.Token
	errorList *errors.ErrorList

	// Pratt parser function maps
	prefixParseFns map[lexer.TokenType]prefixParseFn
	infixParseFns  map[lexer.TokenType]infixParseFn
}

type (
	prefixParseFn func() ast.Expression
	infixParseFn  func(ast.Expression) ast.Expression
)

// New creates a new Parser instance.
func New(l *lexer.Lexer) *Parser {
	p := &Parser{
		lexer:     l,
		errorList: errors.NewErrorList(),
	}

	// Register prefix parse functions
	p.prefixParseFns = make(map[lexer.TokenType]prefixParseFn)
	p.registerPrefix(lexer.IDENT, p.parseIdentifier)
	p.registerPrefix(lexer.NUMBER, p.parseNumberLiteral)
	p.registerPrefix(lexer.STRING, p.parseStringLiteral)
	p.registerPrefix(lexer.TRUE, p.parseBooleanLiteral)
	p.registerPrefix(lexer.FALSE, p.parseBooleanLiteral)
	p.registerPrefix(lexer.BANG, p.parseUnaryExpression)
	p.registerPrefix(lexer.MINUS, p.parseUnaryExpression)
	p.registerPrefix(lexer.LPAREN, p.parseGroupedExpression)

	// Register infix parse functions
	p.infixParseFns = make(map[lexer.TokenType]infixParseFn)
	p.registerInfix(lexer.PLUS, p.parseBinaryExpression)
	p.registerInfix(lexer.MINUS, p.parseBinaryExpression)
	p.registerInfix(lexer.SLASH, p.parseBinaryExpression)
	p.registerInfix(lexer.ASTERISK, p.parseBinaryExpression)
	p.registerInfix(lexer.EQ, p.parseBinaryExpression)
	p.registerInfix(lexer.NOT_EQ, p.parseBinaryExpression)
	p.registerInfix(lexer.LT, p.parseBinaryExpression)
	p.registerInfix(lexer.GT, p.parseBinaryExpression)
	p.registerInfix(lexer.LTE, p.parseBinaryExpression)
	p.registerInfix(lexer.GTE, p.parseBinaryExpression)
	p.registerInfix(lexer.LPAREN, p.parseCallExpression)

	// Read two tokens to initialize curToken and peekToken
	p.nextToken()
	p.nextToken()

	return p
}

// Errors returns the list of parser errors.
func (p *Parser) Errors() *errors.ErrorList {
	return p.errorList
}

// nextToken advances both curToken and peekToken.
func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	p.peekToken = p.lexer.NextToken()
}

// curTokenIs returns true if the current token type matches.
func (p *Parser) curTokenIs(t lexer.TokenType) bool {
	return p.curToken.Type == t
}

// peekTokenIs returns true if the peek token type matches.
func (p *Parser) peekTokenIs(t lexer.TokenType) bool {
	return p.peekToken.Type == t
}

// expectPeek checks the peek token type and advances if it matches.
func (p *Parser) expectPeek(t lexer.TokenType) bool {
	if p.peekTokenIs(t) {
		p.nextToken()
		return true
	}
	p.peekError(t)
	return false
}

// peekPrecedence returns the precedence of the peek token.
func (p *Parser) peekPrecedence() int {
	if prec, ok := precedences[p.peekToken.Type]; ok {
		return prec
	}
	return LOWEST
}

// curPrecedence returns the precedence of the current token.
func (p *Parser) curPrecedence() int {
	if prec, ok := precedences[p.curToken.Type]; ok {
		return prec
	}
	return LOWEST
}

// registerPrefix registers a prefix parse function.
func (p *Parser) registerPrefix(tokenType lexer.TokenType, fn prefixParseFn) {
	p.prefixParseFns[tokenType] = fn
}

// registerInfix registers an infix parse function.
func (p *Parser) registerInfix(tokenType lexer.TokenType, fn infixParseFn) {
	p.infixParseFns[tokenType] = fn
}

// addError adds a parser error.
func (p *Parser) addError(message string, pos errors.Position) {
	err := errors.NewCompilerError(errors.SyntaxError, message, pos)
	p.errorList.Add(err)
}

// peekError adds an error for an unexpected peek token.
func (p *Parser) peekError(t lexer.TokenType) {
	msg := fmt.Sprintf("expected next token to be %s, got %s instead",
		t, p.peekToken.Type)
	pos := errors.NewPosition(p.peekToken.Line, p.peekToken.Column, p.peekToken.Offset)
	p.addError(msg, pos)
}

// noPrefixParseFnError adds an error for a token with no prefix parse function.
func (p *Parser) noPrefixParseFnError(t lexer.TokenType) {
	msg := fmt.Sprintf("no prefix parse function for %s found", t)
	pos := errors.NewPosition(p.curToken.Line, p.curToken.Column, p.curToken.Offset)
	p.addError(msg, pos)
}

// ParseProgram parses the entire program and returns the AST.
func (p *Parser) ParseProgram() *ast.Program {
	program := &ast.Program{
		Statements: []ast.Statement{},
		Pos:        errors.NewPosition(1, 1, 0),
	}

	for !p.curTokenIs(lexer.EOF) {
		stmt := p.parseStatement()
		if stmt != nil {
			program.Statements = append(program.Statements, stmt)
		}
		p.nextToken()
	}

	// Merge lexer errors into parser errors
	if p.lexer.Errors().HasErrors() {
		for _, err := range p.lexer.Errors().Errors() {
			p.errorList.Add(err)
		}
	}

	return program
}

// parseStatement parses a statement based on the current token.
func (p *Parser) parseStatement() ast.Statement {
	switch p.curToken.Type {
	case lexer.LET:
		return p.parseLetStatement()
	case lexer.RETURN:
		return p.parseReturnStatement()
	case lexer.FUNCTION:
		return p.parseFunctionDeclaration()
	case lexer.IF:
		return p.parseIfStatement()
	default:
		return p.parseExpressionStatement()
	}
}

// parseLetStatement parses a let statement.
func (p *Parser) parseLetStatement() *ast.LetStatement {
	pos := errors.NewPosition(p.curToken.Line, p.curToken.Column, p.curToken.Offset)
	stmt := &ast.LetStatement{Pos: pos}

	if !p.expectPeek(lexer.IDENT) {
		return nil
	}

	stmt.Name = &ast.Identifier{
		Token: p.curToken.Literal,
		Value: p.curToken.Literal,
		Pos:   errors.NewPosition(p.curToken.Line, p.curToken.Column, p.curToken.Offset),
	}

	if !p.expectPeek(lexer.ASSIGN) {
		return nil
	}

	p.nextToken()
	stmt.Value = p.parseExpression(LOWEST)

	// Optional semicolon
	if p.peekTokenIs(lexer.SEMICOLON) {
		p.nextToken()
	}

	return stmt
}

// parseReturnStatement parses a return statement.
func (p *Parser) parseReturnStatement() *ast.ReturnStatement {
	pos := errors.NewPosition(p.curToken.Line, p.curToken.Column, p.curToken.Offset)
	stmt := &ast.ReturnStatement{Pos: pos}

	p.nextToken()

	// Return can be without a value
	if p.curTokenIs(lexer.SEMICOLON) || p.curTokenIs(lexer.RBRACE) {
		return stmt
	}

	stmt.Value = p.parseExpression(LOWEST)

	// Optional semicolon
	if p.peekTokenIs(lexer.SEMICOLON) {
		p.nextToken()
	}

	return stmt
}

// parseExpressionStatement parses an expression statement.
func (p *Parser) parseExpressionStatement() *ast.ExpressionStatement {
	pos := errors.NewPosition(p.curToken.Line, p.curToken.Column, p.curToken.Offset)
	stmt := &ast.ExpressionStatement{
		Expression: p.parseExpression(LOWEST),
		Pos:        pos,
	}

	// Optional semicolon
	if p.peekTokenIs(lexer.SEMICOLON) {
		p.nextToken()
	}

	return stmt
}

// parseBlockStatement parses a block statement.
func (p *Parser) parseBlockStatement() *ast.BlockStatement {
	pos := errors.NewPosition(p.curToken.Line, p.curToken.Column, p.curToken.Offset)
	block := &ast.BlockStatement{
		Statements: []ast.Statement{},
		Pos:        pos,
	}

	p.nextToken()

	for !p.curTokenIs(lexer.RBRACE) && !p.curTokenIs(lexer.EOF) {
		stmt := p.parseStatement()
		if stmt != nil {
			block.Statements = append(block.Statements, stmt)
		}
		p.nextToken()
	}

	return block
}

// parseIfStatement parses an if/else statement.
func (p *Parser) parseIfStatement() *ast.IfStatement {
	pos := errors.NewPosition(p.curToken.Line, p.curToken.Column, p.curToken.Offset)
	stmt := &ast.IfStatement{Pos: pos}

	// Parse condition (optionally wrapped in parentheses)
	if p.peekTokenIs(lexer.LPAREN) {
		p.nextToken() // consume 'if'
		p.nextToken() // consume '('
		stmt.Condition = p.parseExpression(LOWEST)
		if !p.expectPeek(lexer.RPAREN) {
			return nil
		}
	} else {
		p.nextToken()
		stmt.Condition = p.parseExpression(LOWEST)
	}

	if !p.expectPeek(lexer.LBRACE) {
		return nil
	}

	stmt.Consequence = p.parseBlockStatement()

	// Optional else clause
	if p.peekTokenIs(lexer.ELSE) {
		p.nextToken()

		if !p.expectPeek(lexer.LBRACE) {
			return nil
		}

		stmt.Alternative = p.parseBlockStatement()
	}

	return stmt
}

// parseFunctionDeclaration parses a function declaration.
func (p *Parser) parseFunctionDeclaration() *ast.FunctionDeclaration {
	pos := errors.NewPosition(p.curToken.Line, p.curToken.Column, p.curToken.Offset)
	fn := &ast.FunctionDeclaration{Pos: pos}

	if !p.expectPeek(lexer.IDENT) {
		return nil
	}

	fn.Name = &ast.Identifier{
		Token: p.curToken.Literal,
		Value: p.curToken.Literal,
		Pos:   errors.NewPosition(p.curToken.Line, p.curToken.Column, p.curToken.Offset),
	}

	if !p.expectPeek(lexer.LPAREN) {
		return nil
	}

	fn.Parameters = p.parseFunctionParameters()

	if !p.expectPeek(lexer.LBRACE) {
		return nil
	}

	fn.Body = p.parseBlockStatement()

	return fn
}

// parseFunctionParameters parses function parameters.
func (p *Parser) parseFunctionParameters() []*ast.Identifier {
	params := []*ast.Identifier{}

	if p.peekTokenIs(lexer.RPAREN) {
		p.nextToken()
		return params
	}

	p.nextToken()

	param := &ast.Identifier{
		Token: p.curToken.Literal,
		Value: p.curToken.Literal,
		Pos:   errors.NewPosition(p.curToken.Line, p.curToken.Column, p.curToken.Offset),
	}
	params = append(params, param)

	for p.peekTokenIs(lexer.COMMA) {
		p.nextToken() // consume comma
		p.nextToken() // move to next parameter

		param := &ast.Identifier{
			Token: p.curToken.Literal,
			Value: p.curToken.Literal,
			Pos:   errors.NewPosition(p.curToken.Line, p.curToken.Column, p.curToken.Offset),
		}
		params = append(params, param)
	}

	if !p.expectPeek(lexer.RPAREN) {
		return nil
	}

	return params
}

// parseExpression parses an expression using Pratt parsing.
func (p *Parser) parseExpression(precedence int) ast.Expression {
	prefix := p.prefixParseFns[p.curToken.Type]
	if prefix == nil {
		p.noPrefixParseFnError(p.curToken.Type)
		return nil
	}

	leftExp := prefix()

	for !p.peekTokenIs(lexer.SEMICOLON) && precedence < p.peekPrecedence() {
		infix := p.infixParseFns[p.peekToken.Type]
		if infix == nil {
			return leftExp
		}

		p.nextToken()
		leftExp = infix(leftExp)
	}

	return leftExp
}

// parseIdentifier parses an identifier.
func (p *Parser) parseIdentifier() ast.Expression {
	return &ast.Identifier{
		Token: p.curToken.Literal,
		Value: p.curToken.Literal,
		Pos:   errors.NewPosition(p.curToken.Line, p.curToken.Column, p.curToken.Offset),
	}
}

// parseNumberLiteral parses a number literal.
func (p *Parser) parseNumberLiteral() ast.Expression {
	lit := &ast.NumberLiteral{
		Token: p.curToken.Literal,
		Value: p.curToken.Literal,
		Pos:   errors.NewPosition(p.curToken.Line, p.curToken.Column, p.curToken.Offset),
	}

	// Validate the number format
	_, err := strconv.ParseFloat(p.curToken.Literal, 64)
	if err != nil {
		msg := fmt.Sprintf("could not parse %q as number", p.curToken.Literal)
		p.addError(msg, lit.Pos)
		return nil
	}

	return lit
}

// parseStringLiteral parses a string literal.
func (p *Parser) parseStringLiteral() ast.Expression {
	return &ast.StringLiteral{
		Token: p.curToken.Literal,
		Value: p.curToken.Literal,
		Pos:   errors.NewPosition(p.curToken.Line, p.curToken.Column, p.curToken.Offset),
	}
}

// parseBooleanLiteral parses a boolean literal.
func (p *Parser) parseBooleanLiteral() ast.Expression {
	return &ast.BooleanLiteral{
		Token: p.curToken.Literal,
		Value: p.curTokenIs(lexer.TRUE),
		Pos:   errors.NewPosition(p.curToken.Line, p.curToken.Column, p.curToken.Offset),
	}
}

// parseUnaryExpression parses a unary expression.
func (p *Parser) parseUnaryExpression() ast.Expression {
	expr := &ast.UnaryExpression{
		Operator: p.curToken.Literal,
		Pos:      errors.NewPosition(p.curToken.Line, p.curToken.Column, p.curToken.Offset),
	}

	p.nextToken()
	expr.Right = p.parseExpression(PREFIX)

	return expr
}

// parseBinaryExpression parses a binary expression.
func (p *Parser) parseBinaryExpression(left ast.Expression) ast.Expression {
	expr := &ast.BinaryExpression{
		Left:     left,
		Operator: p.curToken.Literal,
		Pos:      errors.NewPosition(p.curToken.Line, p.curToken.Column, p.curToken.Offset),
	}

	precedence := p.curPrecedence()
	p.nextToken()
	expr.Right = p.parseExpression(precedence)

	return expr
}

// parseGroupedExpression parses a grouped expression.
func (p *Parser) parseGroupedExpression() ast.Expression {
	p.nextToken()

	exp := p.parseExpression(LOWEST)

	if !p.expectPeek(lexer.RPAREN) {
		return nil
	}

	return exp
}

// parseCallExpression parses a function call expression.
func (p *Parser) parseCallExpression(function ast.Expression) ast.Expression {
	expr := &ast.CallExpression{
		Function: function,
		Pos:      errors.NewPosition(p.curToken.Line, p.curToken.Column, p.curToken.Offset),
	}
	expr.Arguments = p.parseCallArguments()
	return expr
}

// parseCallArguments parses function call arguments.
func (p *Parser) parseCallArguments() []ast.Expression {
	args := []ast.Expression{}

	if p.peekTokenIs(lexer.RPAREN) {
		p.nextToken()
		return args
	}

	p.nextToken()
	args = append(args, p.parseExpression(LOWEST))

	for p.peekTokenIs(lexer.COMMA) {
		p.nextToken() // consume comma
		p.nextToken() // move to next argument
		args = append(args, p.parseExpression(LOWEST))
	}

	if !p.expectPeek(lexer.RPAREN) {
		return nil
	}

	return args
}
