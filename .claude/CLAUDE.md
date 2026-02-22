# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Purpose

A hands-on Go learning project for developers coming from .NET / TypeScript. Each exercise in `src/exercises/` contains commented explanations, C#/TypeScript comparisons, and `// TODO:` stubs to fill in. Each has a `main()` that prints results when run.

## Commands

All commands must be run from `src/`:

```bash
# Run a specific exercise
go run ./exercises/01_basics/
go run ./exercises/02_functions/
# etc.

# Build all packages (catches compile errors across the whole tree)
go build ./...

# Run a solution to see expected output
go run ./solutions/01_basics/
```

## Structure

```
src/
├── go.mod                  # module: github.com/you/go-learn, go 1.22
├── exercises/              # stubs with TODOs for the learner to fill in
│   ├── 01_basics/          # variables, types, control flow
│   ├── 02_functions/       # functions, multiple return values
│   ├── 03_structs/         # structs and methods
│   ├── 04_interfaces/      # interfaces and polymorphism
│   ├── 05_errors/          # error values and handling
│   ├── 06_goroutines/      # concurrency with goroutines
│   ├── 07_channels/        # channels for communication
│   └── 08_stdlib/          # standard library
└── solutions/              # reference implementations, one per exercise
```

Each exercise and solution is its own `package main` with its own `main()` — they are standalone programs, not a shared package.

## Key Go Conventions in This Codebase

- Unused variables and unused imports are **compile errors** in Go.
- Use `_ = varName` as a placeholder when a variable isn't used yet (common in exercise stubs).
- `:=` is short variable declaration (declare + assign); only valid inside functions.
- No external dependencies — `go.mod` has no `require` block.
