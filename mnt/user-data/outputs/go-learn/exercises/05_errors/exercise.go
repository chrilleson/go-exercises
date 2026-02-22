// Exercise 05 — Error Handling
//
// Go has no exceptions. Errors are just values — a function that can fail returns
// (result, error) and the caller checks it. This feels verbose at first but makes
// failure paths explicit and easy to trace.
//
// The built-in `error` interface is simply:
//   type error interface {
//       Error() string
//   }
//
// C# equivalent: instead of `throw new InvalidOperationException("msg")`,
//   you return `fmt.Errorf("msg")` and the caller does `if err != nil { ... }`.
//
// TS equivalent: instead of `throw new Error("msg")`,
//   you return `[result, error]` tuples (Go makes this a first-class language feature).
//
// Run this exercise:
//   go run ./exercises/05_errors/

package main

import (
	"errors"
	"fmt"
)

// ─────────────────────────────────────────────────────────────────────────────
// SECTION 1: Returning and checking errors
// ─────────────────────────────────────────────────────────────────────────────
//
// The pattern:
//   func doSomething(input string) (string, error) {
//       if input == "" {
//           return "", errors.New("input cannot be empty")
//       }
//       return "result", nil     // nil = no error (success)
//   }
//
//   result, err := doSomething("hello")
//   if err != nil {
//       fmt.Println("failed:", err)
//       return
//   }
//   fmt.Println(result)  // safe to use

// TODO: Write a function `divide(a, b float64) (float64, error)` that:
//   - Returns an error if b is 0 ("cannot divide by zero")
//   - Otherwise returns a / b and nil

// TODO: Write a function `parseAge(s string) (int, error)` that:
//   - Converts a string to an int using strconv.Atoi
//   - Returns an error if the age is negative ("age cannot be negative")
//   - Returns the parsed age otherwise
//
// Add "strconv" to the import block above.
// strconv.Atoi(s) returns (int, error) — check that error first!

// ─────────────────────────────────────────────────────────────────────────────
// SECTION 2: Custom error types
// ─────────────────────────────────────────────────────────────────────────────
//
// Since `error` is just an interface, any struct with an `Error() string` method
// is a valid error. Custom error types let callers inspect the error's fields.
//
//   type ValidationError struct {
//       Field   string
//       Message string
//   }
//   func (e *ValidationError) Error() string {
//       return fmt.Sprintf("validation failed on %s: %s", e.Field, e.Message)
//   }

// TODO: Define a `NotFoundError` struct with:
//   - Resource  string   (e.g. "user")
//   - ID        int
// Implement the error interface on it.
// Error() should return something like: `user with id 42 not found`

// TODO: Write a function `findUser(id int) (string, error)` that:
//   - Returns "Alice" if id == 1
//   - Returns "Bob" if id == 2
//   - Returns a *NotFoundError for any other id

// ─────────────────────────────────────────────────────────────────────────────
// SECTION 3: errors.Is and errors.As
// ─────────────────────────────────────────────────────────────────────────────
//
// To check error types at the call site, use:
//
//   errors.Is(err, target)    → checks if err matches a specific sentinel error value
//   errors.As(err, &target)   → checks if err can be unwrapped to a specific type
//
// errors.As is the equivalent of C# `catch (SpecificException ex)`.
//
//   var nfe *NotFoundError
//   if errors.As(err, &nfe) {
//       fmt.Println("not found:", nfe.Resource, nfe.ID)
//   }
//
// Sentinel errors are package-level error variables used with errors.Is:
//   var ErrNotFound = errors.New("not found")

// TODO: Declare a package-level sentinel: var ErrDivisionByZero = errors.New("division by zero")
// Update your divide() function to return ErrDivisionByZero instead of a new error each time.

// ─────────────────────────────────────────────────────────────────────────────
// SECTION 4: Wrapping errors
// ─────────────────────────────────────────────────────────────────────────────
//
// fmt.Errorf with %w wraps an error, preserving the original for errors.Is / errors.As:
//
//   err := fmt.Errorf("loading config: %w", originalErr)
//
// This is like chaining exceptions in C#. The %w verb is the key — use it
// whenever you want the caller to be able to unwrap and inspect the original.

// TODO: Write a function `loadConfig(path string) error` that:
//   - Calls a helper `readFile(path string) error` (you can simulate it — just return
//     an error if path is empty: errors.New("path is empty"))
//   - Wraps the error: fmt.Errorf("loadConfig: %w", err)
//   - The caller should be able to inspect the original error via errors.Unwrap

var _ = errors.New // remove once you use errors package

func main() {
	// TODO: Test divide — try 10/2 and 10/0. Check errors.Is for ErrDivisionByZero.

	// TODO: Test parseAge — try "25", "-1", "abc".

	// TODO: Test findUser — try IDs 1, 2, and 99.
	// Use errors.As to extract the *NotFoundError and print its fields.

	// TODO: Test loadConfig — try an empty path and a non-empty one.
	// Print the wrapped error and use errors.Unwrap to show the original.

	fmt.Println("Exercise 05 complete!")
}
