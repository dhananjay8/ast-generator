# Architecture Overview

This document provides a comprehensive overview of the AST generator's architecture, design decisions, and extension points.

## High-Level Architecture

```
┌─────────────┐
│   Source    │
│    Code     │
└──────┬──────┘
       │
       ▼
┌─────────────┐
│    Lexer    │  Tokenization
│  (Scanner)  │  Position Tracking
└──────┬──────┘  Error Detection
       │
       │ Token Stream
       ▼
┌─────────────┐
│   Parser    │  Syntax Analysis
│ (Recursive  │  AST Construction
│  Descent)   │  Error Recovery
└──────┬──────┘
       │
       │ AST
       ▼
┌─────────────┐
│  Visitor    │  AST Traversal
│  Pattern    │  Analysis/Transform
└──────┬──────┘
       │
       ▼
┌─────────────┐
│   Output    │  JSON AST
│  (Phase 1)  │  LLVM IR (Phase 2)
└─────────────┘
```

## Core Components

### 1. Lexer (Tokenizer)

**Location**: `internal/lexer/`

**Responsibility**: Convert source code into tokens

**Key Features**:

- Character-by-character scanning
- Position tracking (line, column, offset)
- Keyword recognition
- Number parsing (integers and floats)
- String literal handling
- Comment skipping
- Error reporting with context

**Design Decisions**:

- Single-pass scanning for efficiency
- Look-ahead capability for multi-character operators
- Immutable tokens once created
- Error collection rather than immediate failure

**Example Flow**:

```
"let x = 5;" → [LET, IDENT("x"), ASSIGN, NUMBER("5"), SEMICOLON]
```

### 2. Parser

**Location**: `internal/parser/`

**Responsibility**: Build AST from token stream

**Key Features**:

- Recursive descent parsing
- Pratt parsing for expressions (operator precedence)
- Error recovery and reporting
- Look-ahead for decision making
- Support for precedence climbing

**Design Decisions**:

- Hand-written (no parser generator) for control and debuggability
- Top-down parsing strategy
- Separate parsing functions for each grammar rule
- Prefix/infix function maps for extensibility
- No backtracking (deterministic parsing)

**Parsing Strategy**:

1. **Statements**: Dispatched by leading token type

   ```go
   switch curToken.Type {
   case LET:     return parseLetStatement()
   case RETURN:  return parseReturnStatement()
   case FUNCTION: return parseFunctionDeclaration()
   default:      return parseExpressionStatement()
   }
   ```

2. **Expressions**: Pratt parsing with precedence
   ```go
   func parseExpression(precedence int) Expression {
       prefix := prefixParseFns[curToken.Type]
       leftExp := prefix()

       while precedence < peekPrecedence() {
           infix := infixParseFns[peekToken.Type]
           leftExp = infix(leftExp)
       }

       return leftExp
   }
   ```

### 3. AST (Abstract Syntax Tree)

**Location**: `internal/ast/`

**Responsibility**: Represent program structure

**Node Hierarchy**:

```
Node (interface)
├── Statement (interface)
│   ├── LetStatement
│   ├── ReturnStatement
│   ├── ExpressionStatement
│   ├── BlockStatement
│   ├── IfStatement
│   └── FunctionDeclaration
│
└── Expression (interface)
    ├── Identifier
    ├── NumberLiteral
    ├── StringLiteral
    ├── BooleanLiteral
    ├── BinaryExpression
    ├── UnaryExpression
    └── CallExpression
```

**Design Decisions**:

- Immutable nodes (fields set at construction)
- Each node knows its source position
- Nodes implement String() for debugging
- Custom JSON marshaling for clean output
- Interface segregation (Node, Statement, Expression)

**Node Structure**:

```go
type BinaryExpression struct {
    Left     Expression       // Immutable
    Operator string          // Immutable
    Right    Expression       // Immutable
    Pos      errors.Position  // Source location
}
```

### 4. Visitor Pattern

**Location**: `internal/visitor/`

**Responsibility**: Traverse and analyze AST

**Key Features**:

- Generic traversal mechanism
- Extensible without modifying AST
- Base visitor with default implementations
- Type-safe visitor methods

**Design Decisions**:

- Visitor interface for each node type
- BaseVisitor for easy extension
- Error propagation through return values
- Pre-designed for future IR generation

**Usage Pattern**:

```go
type MyVisitor struct {
    visitor.BaseVisitor
}

func (v *MyVisitor) VisitBinaryExpression(node *ast.BinaryExpression) error {
    // Custom logic here
    return v.BaseVisitor.VisitBinaryExpression(node)
}
```

**Future Extension**:

```go
type IRGenerator struct {
    visitor.BaseVisitor
    module *ir.Module
}

func (g *IRGenerator) VisitBinaryExpression(node *ast.BinaryExpression) error {
    // Generate LLVM IR
    left := g.visit(node.Left)
    right := g.visit(node.Right)
    return g.module.EmitBinaryOp(node.Operator, left, right)
}
```

### 5. Error Handling

**Location**: `internal/errors/`

**Responsibility**: Comprehensive error reporting

**Components**:

- **Position**: Source location tracking
- **CompilerError**: Individual error with context
- **ErrorList**: Collection of errors

**Design Decisions**:

- Errors as values (not exceptions)
- Multiple error collection
- Detailed error messages
- Source context in errors

**Error Example**:

```
Syntax Error at 3:5: expected next token to be ), got IDENT instead

let x = (5 + 3 * 2;
             ^
```

### 6. CLI

**Location**: `cmd/astgen/`

**Responsibility**: User interface

**Features**:

- File input
- JSON output
- Version information
- Colorized output
- Exit codes for scripting

## Data Flow

### Compilation Pipeline

```go
// 1. Read source
source := readFile("program.lang")

// 2. Tokenize
lexer := lexer.New(source)

// 3. Parse
parser := parser.New(lexer)
program := parser.ParseProgram()

// 4. Check errors
if parser.Errors().HasErrors() {
    // Report errors
    return
}

// 5. Output or process
json.Marshal(program) // Phase 1
// OR
irGen.Generate(program) // Phase 2
```

## Design Principles

### 1. Separation of Concerns

- Lexer: character → tokens
- Parser: tokens → AST
- Visitor: AST → analysis/output
- Each component has single responsibility

### 2. Immutability

- AST nodes are immutable after creation
- Prevents accidental modification
- Enables safe concurrent traversal (future)

### 3. Error Handling

- Errors are collected, not thrown
- Multiple errors reported in one pass
- Detailed error messages with context

### 4. Extensibility

- Visitor pattern for new operations
- Interface-based design
- No modification of existing code needed

### 5. Type Safety

- Strong typing throughout
- Interfaces for polymorphism
- No type assertions except where necessary

## Extension Points

### Adding New Language Features

1. **Add Token Type** (lexer/token.go)

   ```go
   const (
       // ... existing tokens
       WHILE TokenType = iota
   )
   ```

2. **Add Lexer Support** (lexer/lexer.go)

   ```go
   keywords["while"] = WHILE
   ```

3. **Add AST Node** (ast/statements.go)

   ```go
   type WhileStatement struct {
       Condition Expression
       Body      *BlockStatement
       Pos       errors.Position
   }
   ```

4. **Add Parser Method** (parser/parser.go)

   ```go
   func (p *Parser) parseWhileStatement() *ast.WhileStatement {
       // Implementation
   }
   ```

5. **Update Visitor** (visitor/visitor.go)
   ```go
   type Visitor interface {
       // ... existing methods
       VisitWhileStatement(*ast.WhileStatement) error
   }
   ```

### Adding Analysis Passes

Create a custom visitor:

```go
type TypeChecker struct {
    visitor.BaseVisitor
    symbolTable map[string]Type
}

func (tc *TypeChecker) VisitLetStatement(node *ast.LetStatement) error {
    // Type checking logic
    valueType := tc.inferType(node.Value)
    tc.symbolTable[node.Name.Value] = valueType
    return nil
}
```

## Future Architecture (Phase 2)

### LLVM IR Generation

```
┌─────────────┐
│     AST     │
└──────┬──────┘
       │
       ▼
┌─────────────┐
│  IR Builder │  ← New Component
│  (Visitor)  │
└──────┬──────┘
       │
       ▼
┌─────────────┐
│  LLVM IR    │
│   Module    │
└──────┬──────┘
       │
       ▼
┌─────────────┐
│   Backend   │
│  (Target)   │
└──────┬──────┘
       │
       ▼
┌─────────────┐
│   Machine   │
│    Code     │
└─────────────┘
```

### Planned Components

- **IR Generator** (internal/ir/generator.go)
- **IR Builder** (internal/ir/builder.go)
- **Module** (internal/ir/module.go)
- **Type System** (internal/types/)
- **Symbol Table** (internal/symbols/)
- **Optimization Passes** (internal/optimizer/)

## Performance Considerations

### Current Optimizations

1. **Single-pass lexing**: No backtracking
2. **Minimal allocations**: Reuse token structures where possible
3. **Efficient string handling**: Use string interning for keywords
4. **Lazy evaluation**: Parse on demand

### Future Optimizations

1. **Parallel parsing**: For independent top-level declarations
2. **IR caching**: Cache generated IR
3. **Incremental compilation**: Only recompile changed code
4. **Symbol table optimization**: Hash maps for O(1) lookups

## Testing Strategy

### Unit Tests

- Each component tested independently
- Table-driven tests for comprehensive coverage
- Edge cases and error paths

### Integration Tests

- End-to-end parsing of complete programs
- Snapshot testing for AST output

### Future Tests

- Performance benchmarks
- Fuzzing for parser robustness
- Property-based testing

## Conclusion

The architecture is designed for:

- **Clarity**: Easy to understand and maintain
- **Extensibility**: New features without breaking changes
- **Performance**: Efficient single-pass compilation
- **Correctness**: Strong typing and comprehensive testing
- **Future-proof**: Ready for LLVM IR and optimization phases
