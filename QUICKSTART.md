# Quick Reference Guide

## Installation

```bash
# From source
git clone https://github.com/dhananjay8/ast-generator.git
cd ast-generator
make install

# Or build locally
make build
# Binary will be in ./bin/astgen
```

## Basic Usage

```bash
# Parse and validate
astgen program.lang

# Generate AST as JSON
astgen program.lang --ast

# Show version
astgen --version

# Show help
astgen --help
```

## Language Syntax Quick Reference

### Variables

```javascript
let x = 5;
let name = "Alice";
let flag = true;
```

### Functions

```javascript
fn add(a, b) {
  return a + b;
}

fn greet(name) {
  return "Hello, " + name;
}
```

### Operators

**Arithmetic**: `+`, `-`, `*`, `/`

```javascript
let sum = a + b;
let product = x * y;
```

**Comparison**: `==`, `!=`, `<`, `>`, `<=`, `>=`

```javascript
let isEqual = a == b;
let isGreater = x > y;
```

**Unary**: `-` (negation), `!` (logical not)

```javascript
let negative = -x;
let opposite = !flag;
```

### Control Flow

**If Statement**

```javascript
if (x > 0) {
  return x;
}
```

**If-Else Statement**

```javascript
if (condition) {
  return true;
} else {
  return false;
}
```

### Function Calls

```javascript
let result = add(1, 2);
let nested = outer(inner(x));
```

### Comments

```javascript
// This is a single-line comment
let x = 5; // Comments can be at end of line
```

## Common Commands

```bash
# Development
make build          # Build binary
make test           # Run tests
make test-coverage  # Run tests with coverage
make lint           # Run linters
make clean          # Clean build artifacts

# Running examples
astgen examples/simple.lang --ast
astgen examples/complex.lang --ast
astgen examples/fibonacci.lang --ast
```

## AST Structure

### Program

```json
{
  "type": "Program",
  "statements": [...]
}
```

### Variable Declaration

```json
{
  "type": "VariableDeclaration",
  "name": { "type": "Identifier", "name": "x" },
  "value": { "type": "NumberLiteral", "value": "5" }
}
```

### Function Declaration

```json
{
  "type": "FunctionDeclaration",
  "id": {"type": "Identifier", "name": "add"},
  "params": [...],
  "body": {"type": "BlockStatement", "body": [...]}
}
```

### Binary Expression

```json
{
  "type": "BinaryExpression",
  "operator": "+",
  "left": {...},
  "right": {...}
}
```

## Operator Precedence

| Level       | Operators            | Associativity |
| ----------- | -------------------- | ------------- |
| 1 (Lowest)  | `==`, `!=`           | Left          |
| 2           | `<`, `>`, `<=`, `>=` | Left          |
| 3           | `+`, `-`             | Left          |
| 4           | `*`, `/`             | Left          |
| 5           | `-` (unary), `!`     | Right         |
| 6 (Highest) | `()` (call)          | Left          |

## Example Programs

### Simple Example

```javascript
let x = 5;
let y = 10;

fn add(a, b) {
  return a + b;
}

let result = add(x, y);

if (result > 10) {
  return true;
} else {
  return false;
}
```

### Fibonacci

```javascript
fn fibonacci(n) {
  if (n <= 1) {
    return n;
  } else {
    return fibonacci(n - 1) + fibonacci(n - 2);
  }
}

let result = fibonacci(10);
return result;
```

## File Locations

| Component | Location            |
| --------- | ------------------- |
| Lexer     | `internal/lexer/`   |
| Parser    | `internal/parser/`  |
| AST       | `internal/ast/`     |
| Visitor   | `internal/visitor/` |
| Errors    | `internal/errors/`  |
| CLI       | `cmd/astgen/`       |
| Tests     | `tests/`            |
| Docs      | `docs/`             |
| Examples  | `examples/`         |

## Documentation

- [README.md](README.md) - Main documentation
- [docs/grammar.md](docs/grammar.md) - Language grammar specification
- [docs/architecture.md](docs/architecture.md) - Architecture overview
- [docs/implementation-summary.md](docs/implementation-summary.md) - Implementation details
- [CONTRIBUTING.md](CONTRIBUTING.md) - Contribution guidelines

## Error Messages

Errors include line and column information:

```
Syntax Error at 3:5: expected next token to be ), got IDENT instead

let x = (5 + 3 * 2;
             ^
```

## Exit Codes

- `0` - Success
- `1` - Compilation error or file not found

## Tips

1. Use `--ast` to see the full AST structure
2. Check examples/ for working programs
3. Semicolons are optional at end of statements
4. Comments start with `//`
5. Parentheses can be used for grouping expressions

## Getting Help

- Read the [README.md](README.md)
- Check [docs/grammar.md](docs/grammar.md) for syntax
- See [examples/](examples/) for working code
- Open an issue on GitHub for bugs or questions

## License

MIT License - See [LICENSE](LICENSE) file
