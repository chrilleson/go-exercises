# go-learn

A hands-on Go learning project for developers coming from .NET / TypeScript.

## Structure

```
go-exercises/
├── README.md
└── src/
    ├── go.mod
    ├── exercises/
    │   ├── 01_basics/          exercise.go
    │   ├── 02_functions/       exercise.go
    │   ├── 03_structs/         exercise.go
    │   ├── 04_interfaces/      exercise.go
    │   ├── 05_errors/          exercise.go
    │   ├── 06_goroutines/      exercise.go
    │   ├── 07_channels/        exercise.go
    │   └── 08_stdlib/          exercise.go
    └── solutions/              (peek when stuck!)
        └── ...
```

Each `exercise.go` contains:
- A brief explanation of the concept
- Comparisons to C# / TypeScript where relevant
- `// TODO:` stubs for you to fill in
- A `main()` that runs and prints results so you get immediate feedback

## How to work through it

```bash
# Run a specific exercise (from src/)
go run ./exercises/01_basics/

# Once you fill in the TODOs, it should print results without errors.
# If it compiles and prints what you expect — you got it!
```

## Prerequisites

```bash
# CachyOS / Arch
sudo pacman -S go

# Verify
go version
```

## Tips

- Go is strict: unused variables and unused imports are **compile errors**.
- `:=` is "declare + assign" (like `var x =` in C# / `const x =` in TS).
- There are no classes — only structs with methods.
- Errors are values, not exceptions.
- The zero value of every type is valid (0, "", false, nil) — no undefined/null surprises.
