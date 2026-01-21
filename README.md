# AST Generator

A production-grade Abstract Syntax Tree (AST) generator written in idiomatic Go, designed for extensibility and future LLVM IR generation support.

[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

## Features

- **Lexical Analysis**: Full-featured tokenizer with position tracking and error reporting
- **Recursive Descent Parser**: Hand-written parser with operator precedence handling
- **Rich AST**: Comprehensive node types for expressions and statements
- **Visitor Pattern**: Extensible visitor framework for AST traversal
- **Error Handling**: Compiler-style errors with line/column information
- **JSON Output**: Pretty-printed AST in JSON format
- **Production Ready**: Clean, tested, documented code following Go best practices

## Language Support

The AST generator supports a simple but complete programming language with:

- **Variables**: `let x = 5;`
- **Functions**: `fn add(a, b) { return a + b; }`
- **Literals**: Numbers (`123`, `3.14`), Strings (`"hello"`), Booleans (`true`, `false`)
- **Binary Operations**: `+`, `-`, `*`, `/`, `==`, `!=`, `<`, `>`, `<=`, `>=`
- **Unary Operations**: `-`, `!`
- **Conditionals**: `if (condition) { } else { }`
- **Function Calls**: `add(1, 2)`
- **Return Statements**: `return value;`
- **Comments**: `// single-line comments`

## Installation

### From Source

```bash
git clone https://github.com/dhananjay8/ast-generator.git
cd ast-generator
make install
```

### Build Locally

```bash
make build
# Binary will be in ./bin/astgen
```

## Usage

### Basic Usage

```bash
# Parse and validate a program
astgen examples/simple.lang

# Generate and output AST as JSON
astgen examples/simple.lang --ast

# Show version
astgen --version

# Show help
astgen --help
```

### Example Program

Create a file `program.lang`:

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

Run the AST generator:

```bash
astgen program.lang --ast
```

### Example AST Output

```json
{
  "type": "Program",
  "statements": [
    {
      "type": "VariableDeclaration",
      "name": {
        "type": "Identifier",
        "name": "x",
        "pos": { "Line": 1, "Column": 5, "Offset": 4 }
      },
      "value": {
        "type": "NumberLiteral",
        "value": "5",
        "pos": { "Line": 1, "Column": 9, "Offset": 8 }
      },
      "pos": { "Line": 1, "Column": 1, "Offset": 0 }
    }
  ]
}
```

## Development

### Prerequisites

- Go 1.22 or higher
- Make (optional, but recommended)

### Build

```bash
make build
```

### Test

```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage
```

### Lint

```bash
make lint
```

### Clean

```bash
make clean
```

## Project Structure

```
ast-generator/
├── cmd/
│   └── astgen/              # CLI entry point
├── internal/
│   ├── lexer/               # Tokenizer
│   ├── parser/              # Recursive descent parser
│   ├── ast/                 # AST node definitions
│   ├── visitor/             # Visitor pattern framework
│   ├── errors/              # Error types and handling
│   ├── ir/                  # (Reserved for LLVM IR - Phase 2)
│   └── utils/               # Utilities
├── tests/                   # Comprehensive tests
├── examples/                # Example programs
├── docs/                    # Documentation
├── Makefile                 # Build automation
└── go.mod                   # Go module definition
```

## Documentation

- [Grammar Specification](docs/grammar.md)
- [Architecture Overview](docs/architecture.md)
- [Implementation Summary](docs/implementation-summary.md)

## Roadmap

### Phase 1 (Current) ✅

- [x] Lexer with full token support
- [x] Recursive descent parser
- [x] Complete AST node types
- [x] Visitor pattern framework
- [x] CLI tool
- [x] Comprehensive tests
- [x] Complete documentation

### Phase 2 (Future)

- [ ] LLVM IR generation
- [ ] Optimization passes
- [ ] Target-independent IR
- [ ] Codegen abstraction layer
- [ ] Type checking
- [ ] Semantic analysis

## Architecture Highlights

- **No Global State**: All state is explicitly passed
- **Strong Typing**: Leverages Go's type system throughout
- **Immutable AST**: AST nodes are immutable after creation
- **Error Recovery**: Parser can recover from errors and continue
- **Extensible**: Visitor pattern allows extension without modifying AST

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Author

Dhananjay Patil ([@dhananjay8](https://github.com/dhananjay8))

## Acknowledgments

- Inspired by modern compiler design principles
- Built with Go's excellent tooling and standard library
- Designed for future LLVM integration
