// Exercise 02 — Functions
//
// Go functions are first-class citizens, like in TypeScript.
// Key differences from C# / TS:
//   - Functions can return MULTIPLE values (this is idiomatic and very common)
//   - No method overloading
//   - Variadic functions use `...` like TS rest params
//   - Functions are types: `func(int) string` is a valid type
//
// Run this exercise:
//   go run ./exercises/02_functions/

package main

import (
	"fmt"
	"strings"
)

// ─────────────────────────────────────────────────────────────────────────────
// SECTION 1: Basic function
// ─────────────────────────────────────────────────────────────────────────────
//
// func name(param type, param type) returnType { }
//
// If multiple params share a type, you can group them:
//   func add(a, b int) int { }       // same as (a int, b int)

// TODO: Write a function called `add` that takes two ints and returns their sum.
func add(a, b int) int {
	return a + b
}

// TODO: Write a function called `greet` that takes a name string
// and returns a greeting string like "Hello, Alice!".
func greet(name string) string {
	return "Hello " + name
}

// ─────────────────────────────────────────────────────────────────────────────
// SECTION 2: Multiple return values  ← uniquely Go
// ─────────────────────────────────────────────────────────────────────────────
//
// This is one of Go's most distinctive features.
// The most common use is returning (result, error) — more on errors in exercise 05.
//
// C# equivalent would be returning a tuple: (int, string)
// TS equivalent: returning an object or [number, string] tuple
//
// func divide(a, b float64) (float64, error) { ... }
// result, err := divide(10, 2)

// TODO: Write a function called `minMax` that takes a slice of ints ([]int)
// and returns two ints: the minimum and maximum values.
// Signature: func minMax(nums []int) (int, int)
//
// Hint: start with mins[0] and maxs[0] as your initial values, then range over the slice.
func minMax(nums []int) (int, int) {
	min, max := nums[0], nums[0]
	for _, v := range nums[1:] {
		switch {
		case v < min:
			min = v
		case v > max:
			max = v
		}
	}
	return min, max
}

// ─────────────────────────────────────────────────────────────────────────────
// SECTION 3: Named return values
// ─────────────────────────────────────────────────────────────────────────────
//
// You can name the return variables in the signature. They're pre-declared and
// a bare `return` will return them. Useful for documentation clarity.
//
//   func split(n int) (x, y int) {
//       x = n / 2
//       y = n - x
//       return   // returns x, y
//   }

// TODO: Write a function called `initials` with named returns (first, last string)
// that takes a full name like "John Doe" and returns the initials "J" and "D".
// Hint: use strings.Split and index into the result.
// strings is already imported above.
var _ = strings.Split // remove this line once you use strings in your function

// ─────────────────────────────────────────────────────────────────────────────
// SECTION 4: Variadic functions
// ─────────────────────────────────────────────────────────────────────────────
//
// Like rest params in TypeScript: function sum(...nums: number[])
// In Go: func sum(nums ...int) int
// Inside the function, `nums` is a []int slice.
//
// You can also spread a slice into a variadic call:
//   nums := []int{1, 2, 3}
//   sum(nums...)    // like TS spread: sum(...nums)

// TODO: Write a variadic function `sum` that takes any number of ints and returns their total.

// ─────────────────────────────────────────────────────────────────────────────
// SECTION 5: Functions as values / closures
// ─────────────────────────────────────────────────────────────────────────────
//
// Functions are first-class in Go, just like in TypeScript.
//
//   double := func(x int) int { return x * 2 }   // anonymous func — like TS arrow fn
//   apply(double, 5)                               // pass as argument
//
// Closures capture variables from the surrounding scope:
//   counter := makeCounter()
//   counter() // 1
//   counter() // 2

// TODO: Write a function `makeCounter` that returns a function (func() int).
// Each time the returned function is called, it should return the next integer (1, 2, 3...).
// This requires a closure — the returned func captures a variable from makeCounter's scope.

// ─────────────────────────────────────────────────────────────────────────────
// SECTION 6: Defer
// ─────────────────────────────────────────────────────────────────────────────
//
// `defer` schedules a function call to run when the surrounding function returns.
// Like C# `using` / `finally`, or TS try/finally — but more ergonomic.
// Deferred calls run in LIFO order (last deferred = first to run).
//
// Common use cases: closing files, unlocking mutexes, cleanup.
//
//   f, _ := os.Open("file.txt")
//   defer f.Close()   // will run when the enclosing function returns, no matter what

// TODO: Write a function `withDefer` that:
//   1. Prints "start"
//   2. Defers a print of "cleanup"
//   3. Prints "end"
// Expected output order: start → end → cleanup

func main() {
	// TODO: Call your functions here and print the results.
	// Examples to try:
	fmt.Println(add(3, 4))
	fmt.Println(greet("Gopher"))
	min, max := minMax([]int{3, 1, 4, 1, 5, 9, 2, 6})
	fmt.Printf("min=%d max=%d\n", min, max)
	//   first, last := initials("John Doe")
	//   fmt.Printf("Initials: %s.%s.\n", first, last)
	//   fmt.Println(sum(1, 2, 3, 4, 5))
	//   counter := makeCounter()
	//   fmt.Println(counter(), counter(), counter())
	//   withDefer()

	fmt.Println("Exercise 02 complete!")
}
