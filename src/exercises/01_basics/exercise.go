// Exercise 01 — Basics: Variables, Types, and Control Flow
//
// Go is statically typed like C#, but type inference is much more common.
// There are no `var` hoisting, no `undefined`, and unused variables are compile errors.
//
// Run this exercise:
//   go run ./exercises/01_basics/

package main

import "fmt"

func main() {
	// ─────────────────────────────────────────────────────────────
	// SECTION 1: Variable declaration
	// ─────────────────────────────────────────────────────────────
	//
	// Go has two common ways to declare variables:
	//
	//   var name string = "Alice"   // explicit — like C# `string name = "Alice"`
	//   name := "Alice"             // short declaration — infers type, only inside functions
	//
	// The := operator is the most common. It means "declare AND assign".
	// You cannot use := to re-declare an existing variable (unless at least one variable on the left is new).

	// TODO: Declare a variable called `name` with your name using :=
	// Then declare `age` as an integer, and `isLearning` as a bool.
	name := "Chris"
	age := 27
	// TODO: Print them using fmt.Println or fmt.Printf
	// fmt.Printf works like Console.WriteLine("{0}", x) or template literals:
	//   fmt.Printf("Hello, %s! You are %d years old.\n", name, age)
	// Common verbs: %s (string), %d (int), %f (float), %v (any), %T (type), %t (bool)
	fmt.Printf("Hello %s! You're %d years old.\n", name, age)
	// ─────────────────────────────────────────────────────────────
	// SECTION 2: Basic types
	// ─────────────────────────────────────────────────────────────
	//
	// Core types: int, int8/16/32/64, float32/float64, string, bool, byte (alias for uint8)
	// Type conversions are ALWAYS explicit — no implicit widening like in C#.
	//   var x int = 42
	//   var y float64 = float64(x)  // must cast explicitly

	// TODO: Declare an int and a float64. Convert the int to float64 and print both.
	myInt := 1
	myFloat := 1.00
	fmt.Printf("My int: %d. My float: %f. My converted int -> float: %f\n", myInt, myFloat, float64(myInt))

	// ─────────────────────────────────────────────────────────────
	// SECTION 3: Constants
	// ─────────────────────────────────────────────────────────────
	//
	// Constants are declared with `const` and must be known at compile time.
	// Untyped constants are flexible — they adapt to context (unlike C# const).

	// TODO: Declare a constant called MaxItems with value 100 and print it.
	const MaxItems = 100
	fmt.Printf("%d\n", MaxItems)

	// ─────────────────────────────────────────────────────────────
	// SECTION 4: If / else
	// ─────────────────────────────────────────────────────────────
	//
	// No parentheses around the condition — braces are mandatory.
	//
	//   if x > 10 {
	//       fmt.Println("big")
	//   } else {
	//       fmt.Println("small")
	//   }
	//
	// Go also has an "init statement" in if, which scopes a variable to the block:
	//   if n := getValue(); n > 0 {
	//       fmt.Println(n) // n only exists here
	//   }

	// TODO: Write an if/else that checks whether age (from Section 1) is >= 18
	// and prints "adult" or "minor" accordingly.
	if age > 18 {
		fmt.Print("Adult\n")
	} else {
		fmt.Print("Minor\n")
	}

	// ─────────────────────────────────────────────────────────────
	// SECTION 5: For loop
	// ─────────────────────────────────────────────────────────────
	//
	// Go has ONE loop keyword: `for`. It covers all C# loop types:
	//
	//   for i := 0; i < 5; i++ { }         // classic for
	//   for condition { }                   // while equivalent
	//   for { }                             // infinite loop (use break to exit)
	//   for i, v := range slice { }         // foreach — like C# foreach or TS for..of
	//
	// `range` returns (index, value). Use _ to discard either:
	//   for _, v := range items { }         // ignore index
	//   for i := range items { }            // ignore value

	// TODO: Use a classic for loop to print the numbers 1 through 5.
	for i := 1; i <= 5; i++ {
		fmt.Println(i)
	}

	// TODO: Declare a slice (like an array/List<T>) of strings:
	//   languages := []string{"Go", "C#", "TypeScript"}
	// Then range over it and print each one with its index.
	languages := []string{"Go", "C#", "TS"}
	for _, v := range languages {
		fmt.Printf("Language: %s\n", v)
	}

	// ─────────────────────────────────────────────────────────────
	// SECTION 6: Switch
	// ─────────────────────────────────────────────────────────────
	//
	// Go switch does NOT fall through by default (unlike C/C#).
	// No need for `break`. Use `fallthrough` keyword if you explicitly want it.
	// Cases can be expressions, not just constants.

	// TODO: Write a switch on a day string ("Monday", "Saturday", etc.)
	// and print whether it's a weekday or weekend.
	day := "Saturday"
	_ = day // remove this line once you use `day` in your switch
	switch day {
	case "Saturday", "Sunday":
		fmt.Print("Weekend\n")
	default:
		fmt.Print("Weekday\n")
	}

	fmt.Println("Exercise 01 complete!")
}
