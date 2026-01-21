# Grammar Specification

This document defines the formal grammar of the language supported by the AST generator.

## Notation

- `::=` means "is defined as"
- `|` means "or"
- `*` means "zero or more"
- `+` means "one or more"
- `?` means "optional"
- `[ ]` denotes optional elements
- `( )` denotes grouping

## Lexical Grammar

### Tokens

```
IDENT      ::= [a-zA-Z_][a-zA-Z0-9_]*
NUMBER     ::= [0-9]+ | [0-9]+\.[0-9]+
STRING     ::= '"' [^"]* '"'
COMMENT    ::= '//' [^\n]*

// Keywords
FUNCTION   ::= 'fn'
LET        ::= 'let'
RETURN     ::= 'return'
IF         ::= 'if'
ELSE       ::= 'else'
TRUE       ::= 'true'
FALSE      ::= 'false'

// Operators
PLUS       ::= '+'
MINUS      ::= '-'
ASTERISK   ::= '*'
SLASH      ::= '/'
BANG       ::= '!'
ASSIGN     ::= '='
EQ         ::= '=='
NOT_EQ     ::= '!='
LT         ::= '<'
GT         ::= '>'
LTE        ::= '<='
GTE        ::= '>='

// Delimiters
COMMA      ::= ','
SEMICOLON  ::= ';'
LPAREN     ::= '('
RPAREN     ::= ')'
LBRACE     ::= '{'
RBRACE     ::= '}'
```

## Syntax Grammar

### Program Structure

```
Program ::= Statement*
```

### Statements

```
Statement ::= LetStatement
            | ReturnStatement
            | ExpressionStatement
            | FunctionDeclaration
            | IfStatement

LetStatement ::= 'let' IDENT '=' Expression ';'?

ReturnStatement ::= 'return' Expression? ';'?

ExpressionStatement ::= Expression ';'?

FunctionDeclaration ::= 'fn' IDENT '(' ParameterList? ')' BlockStatement

IfStatement ::= 'if' '('? Expression ')'? BlockStatement ('else' BlockStatement)?

BlockStatement ::= '{' Statement* '}'

ParameterList ::= IDENT (',' IDENT)*
```

### Expressions

```
Expression ::= BinaryExpression
             | UnaryExpression
             | CallExpression
             | PrimaryExpression

BinaryExpression ::= Expression BinaryOperator Expression

UnaryExpression ::= UnaryOperator Expression

CallExpression ::= Expression '(' ArgumentList? ')'

PrimaryExpression ::= IDENT
                    | NUMBER
                    | STRING
                    | BooleanLiteral
                    | '(' Expression ')'

BinaryOperator ::= '+' | '-' | '*' | '/'
                 | '==' | '!=' | '<' | '>' | '<=' | '>='

UnaryOperator ::= '-' | '!'

BooleanLiteral ::= 'true' | 'false'

ArgumentList ::= Expression (',' Expression)*
```

## Operator Precedence

From lowest to highest precedence:

| Precedence  | Operators            | Associativity |
| ----------- | -------------------- | ------------- |
| 1 (Lowest)  | `==`, `!=`           | Left          |
| 2           | `<`, `>`, `<=`, `>=` | Left          |
| 3           | `+`, `-`             | Left          |
| 4           | `*`, `/`             | Left          |
| 5           | `-` (unary), `!`     | Right         |
| 6 (Highest) | `()` (function call) | Left          |

## Examples

### Variable Declaration

```
let x = 5;
let name = "Alice";
```

### Function Declaration

```
fn add(a, b) {
  return a + b;
}

fn greet(name) {
  return "Hello, " + name;
}
```

### Expressions

```
// Binary expressions
let sum = a + b;
let product = x * y;
let comparison = a > b;

// Unary expressions
let negative = -x;
let negation = !flag;

// Grouped expressions
let result = (a + b) * (c + d);

// Function calls
let value = add(1, 2);
let nested = outer(inner(x));
```

### Control Flow

```
// If statement
if (x > 0) {
  return x;
}

// If-else statement
if (condition) {
  return true;
} else {
  return false;
}

// Nested conditionals
if (a > 0) {
  if (b > 0) {
    return a + b;
  } else {
    return a - b;
  }
}
```

### Comments

```
// This is a single-line comment
let x = 5; // Comments can appear at end of line
```

## Type System (Future)

The grammar is designed to accommodate type annotations in Phase 2:

```
LetStatement ::= 'let' IDENT (':' Type)? '=' Expression ';'?
FunctionDeclaration ::= 'fn' IDENT '(' TypedParameterList? ')' (':' Type)? BlockStatement
TypedParameterList ::= IDENT ':' Type (',' IDENT ':' Type)*
Type ::= 'int' | 'float' | 'string' | 'bool'
```

## Semantic Constraints

1. **Variable Scope**: Variables must be declared before use
2. **Function Arity**: Function calls must match the number of declared parameters
3. **Type Consistency**: Operations must be type-compatible (to be enforced in Phase 2)
4. **Return Statements**: Functions should have return statements on all code paths

## Reserved Words

The following identifiers are reserved and cannot be used as variable or function names:

- `fn`
- `let`
- `return`
- `if`
- `else`
- `true`
- `false`

## Whitespace and Comments

- Whitespace (spaces, tabs, newlines) is ignored except as token separators
- Single-line comments begin with `//` and continue to end of line
- Comments are treated as whitespace

## Limitations

Current limitations (to be addressed in future phases):

1. No multi-line comments
2. No string escape sequences beyond basic support
3. No array or object literals
4. No loop constructs (for, while)
5. No type annotations
6. No module/import system
