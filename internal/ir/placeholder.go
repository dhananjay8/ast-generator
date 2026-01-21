package ir

// This package is reserved for LLVM IR generation (Phase 2).
//
// Planned interfaces:
//
// IRGenerator - Converts AST to LLVM IR
// Module - Represents an IR module
// Builder - IR builder for code generation
//
// The visitor pattern in internal/visitor is designed to support
// IR generation without modifying existing AST nodes.
//
// Future implementation will:
// - Generate LLVM IR from AST
// - Support optimization passes
// - Provide target-independent IR
// - Support codegen abstraction layer
