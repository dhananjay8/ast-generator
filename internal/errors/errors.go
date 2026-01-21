package errors

import (
	"fmt"
	"strings"
)

// ErrorKind represents the kind of error.
type ErrorKind int

const (
	// LexicalError represents a lexical analysis error.
	LexicalError ErrorKind = iota
	// SyntaxError represents a syntax error.
	SyntaxError
	// SemanticError represents a semantic error (for future use).
	SemanticError
)

// String returns the string representation of the error kind.
func (k ErrorKind) String() string {
	switch k {
	case LexicalError:
		return "Lexical Error"
	case SyntaxError:
		return "Syntax Error"
	case SemanticError:
		return "Semantic Error"
	default:
		return "Unknown Error"
	}
}

// CompilerError represents a compiler error with position information.
type CompilerError struct {
	Kind     ErrorKind
	Message  string
	Position Position
	Source   string // Optional: the line of source code where the error occurred
}

// NewCompilerError creates a new CompilerError.
func NewCompilerError(kind ErrorKind, message string, pos Position) *CompilerError {
	return &CompilerError{
		Kind:     kind,
		Message:  message,
		Position: pos,
	}
}

// WithSource adds source code context to the error.
func (e *CompilerError) WithSource(source string) *CompilerError {
	e.Source = source
	return e
}

// Error implements the error interface.
func (e *CompilerError) Error() string {
	if e.Position.IsValid() {
		return fmt.Sprintf("%s at %s: %s", e.Kind, e.Position, e.Message)
	}
	return fmt.Sprintf("%s: %s", e.Kind, e.Message)
}

// DetailedError returns a detailed error message with source context.
func (e *CompilerError) DetailedError() string {
	var b strings.Builder
	
	b.WriteString(e.Error())
	
	if e.Source != "" && e.Position.IsValid() {
		b.WriteString("\n\n")
		b.WriteString(e.Source)
		b.WriteString("\n")
		
		// Add a caret pointer to the error column
		if e.Position.Column > 0 {
			padding := strings.Repeat(" ", e.Position.Column-1)
			b.WriteString(padding)
			b.WriteString("^")
		}
	}
	
	return b.String()
}

// ErrorList represents a list of compiler errors.
type ErrorList struct {
	errors []*CompilerError
}

// NewErrorList creates a new ErrorList.
func NewErrorList() *ErrorList {
	return &ErrorList{
		errors: make([]*CompilerError, 0),
	}
}

// Add adds an error to the list.
func (l *ErrorList) Add(err *CompilerError) {
	l.errors = append(l.errors, err)
}

// HasErrors returns true if there are any errors.
func (l *ErrorList) HasErrors() bool {
	return len(l.errors) > 0
}

// Errors returns all errors.
func (l *ErrorList) Errors() []*CompilerError {
	return l.errors
}

// Error implements the error interface.
func (l *ErrorList) Error() string {
	if len(l.errors) == 0 {
		return "no errors"
	}
	
	if len(l.errors) == 1 {
		return l.errors[0].Error()
	}
	
	var b strings.Builder
	b.WriteString(fmt.Sprintf("%d errors:\n", len(l.errors)))
	for i, err := range l.errors {
		b.WriteString(fmt.Sprintf("  %d. %s\n", i+1, err.Error()))
	}
	return b.String()
}

// DetailedError returns detailed error messages for all errors.
func (l *ErrorList) DetailedError() string {
	if len(l.errors) == 0 {
		return "no errors"
	}
	
	var b strings.Builder
	for i, err := range l.errors {
		if i > 0 {
			b.WriteString("\n\n")
		}
		b.WriteString(err.DetailedError())
	}
	return b.String()
}
