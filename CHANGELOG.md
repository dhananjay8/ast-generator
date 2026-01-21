# AST Generator - Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2026-01-21

### Added
- Complete lexer with all token types
- Recursive descent parser with Pratt parsing for expressions
- Comprehensive AST node definitions
- Visitor pattern framework for AST traversal
- CLI tool with JSON output
- Error handling with position tracking
- Complete documentation (README, grammar, architecture, implementation summary)
- Comprehensive test suite
- Example programs
- Makefile for build automation
- MIT License

### Features
- Variable declarations (`let`)
- Function declarations (`fn`)
- Return statements
- If/else conditionals
- Binary expressions (11 operators)
- Unary expressions (2 operators)
- Function calls
- Literals: numbers, strings, booleans
- Single-line comments

### Phase 1 Complete
- All planned Phase 1 features implemented
- Production-ready code
- Ready for Phase 2 (LLVM IR generation)
