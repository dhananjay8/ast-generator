# Contributing to AST Generator

Thank you for your interest in contributing to the AST Generator project!

## Getting Started

1. Fork the repository
2. Clone your fork: `git clone https://github.com/YOUR-USERNAME/ast-generator.git`
3. Create a feature branch: `git checkout -b feature/your-feature-name`
4. Make your changes
5. Run tests: `make test`
6. Run linters: `make lint`
7. Commit with conventional commits: `git commit -m "feat: add new feature"`
8. Push to your fork: `git push origin feature/your-feature-name`
9. Open a Pull Request

## Development Setup

### Prerequisites
- Go 1.22 or higher
- Make (optional but recommended)
- golangci-lint (optional, for linting)

### Building
```bash
make build
```

### Testing
```bash
make test
make test-coverage
```

### Linting
```bash
make lint
```

## Code Style

- Follow standard Go conventions
- Use `gofmt` for formatting
- Write idiomatic Go code
- Add comments for exported types and functions
- Keep functions focused and small

## Commit Convention

We use [Conventional Commits](https://www.conventionalcommits.org/):

- `feat:` New feature
- `fix:` Bug fix
- `docs:` Documentation changes
- `test:` Test additions or changes
- `refactor:` Code refactoring
- `perf:` Performance improvements
- `chore:` Build process or auxiliary tool changes

## Adding New Features

### Adding New Language Features

1. **Add token type** in `internal/lexer/token.go`
2. **Update lexer** in `internal/lexer/lexer.go`
3. **Create AST node** in appropriate `internal/ast/*.go` file
4. **Add parser method** in `internal/parser/parser.go`
5. **Update visitor** in `internal/visitor/visitor.go`
6. **Add tests** in `tests/`
7. **Update documentation** in `docs/grammar.md`

### Testing Requirements

- All new features must include tests
- Maintain or improve code coverage
- Test both happy path and error cases
- Include integration tests for complex features

## Pull Request Process

1. Ensure all tests pass
2. Update documentation if needed
3. Add entry to CHANGELOG.md
4. Request review from maintainers
5. Address review feedback
6. Squash commits if requested

## Code Review

All submissions require review. We use GitHub pull requests for this purpose.

### Review Criteria

- Code quality and readability
- Test coverage
- Documentation completeness
- Adherence to project architecture
- Performance considerations

## Questions?

Feel free to open an issue for:
- Bug reports
- Feature requests
- Questions about the codebase
- Suggestions for improvements

## License

By contributing, you agree that your contributions will be licensed under the MIT License.
