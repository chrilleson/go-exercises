// Exercise 04 — Interfaces
//
// Go interfaces work differently from C# and TypeScript:
//   - Interfaces are satisfied IMPLICITLY — no `implements` keyword
//   - If your type has all the methods an interface requires, it satisfies it automatically
//   - This is called "structural typing" — similar to TypeScript's duck typing,
//     but enforced at compile time and without any annotation on the struct
//
// This means you can make a type satisfy an interface it was written before,
// from a library you don't control. Very powerful for testing and decoupling.
//
// Run this exercise:
//   go run ./exercises/04_interfaces/

package main

import (
	"fmt"
	"math"
)

// ─────────────────────────────────────────────────────────────────────────────
// SECTION 1: Defining and satisfying an interface
// ─────────────────────────────────────────────────────────────────────────────
//
// type Shape interface {
//     Area() float64
//     Perimeter() float64
// }
//
// Any type with both Area() and Perimeter() methods automatically satisfies Shape.
// No declaration needed on the struct side.

// TODO: Define a `Shape` interface with two methods:
//   Area() float64
//   Perimeter() float64

// TODO: Define a `Circle` struct with a `Radius float64` field.
// Implement Area() and Perimeter() on Circle.
//   Area      = π * r²         (use math.Pi)
//   Perimeter = 2 * π * r

// TODO: Define a `Rectangle` struct with `Width` and `Height float64` fields.
// Implement Area() and Perimeter() on Rectangle.
//   Area      = w * h
//   Perimeter = 2 * (w + h)

var _ = math.Pi // remove once you use math

// ─────────────────────────────────────────────────────────────────────────────
// SECTION 2: Using the interface
// ─────────────────────────────────────────────────────────────────────────────
//
// Once a type satisfies an interface, you can use it anywhere that interface is expected.
// This is polymorphism in Go.

// TODO: Write a function `printShapeInfo(s Shape)` that prints the area and perimeter
// of any Shape passed to it.

// TODO: Write a function `totalArea(shapes []Shape) float64` that sums the areas
// of all shapes in the slice.

// ─────────────────────────────────────────────────────────────────────────────
// SECTION 3: The empty interface and type assertions
// ─────────────────────────────────────────────────────────────────────────────
//
// `any` (alias for `interface{}`) means "any type" — like C# object or TS `unknown`.
// To get the concrete type back, use a type assertion:
//
//   var x any = "hello"
//   s, ok := x.(string)     // ok is true, s is "hello"
//   n, ok := x.(int)        // ok is false, n is 0 (zero value)
//
// Use `ok` form to avoid panics. Without ok: x.(string) panics if wrong type.
//
// Type switch — cleaner when handling multiple types:
//
//   switch v := x.(type) {
//   case string:
//       fmt.Println("string:", v)
//   case int:
//       fmt.Println("int:", v)
//   default:
//       fmt.Println("unknown:", v)
//   }

// TODO: Write a function `describe(x any)` that uses a type switch to print:
//   - If string:  `string: "hello" (length 5)`
//   - If int:     `int: 42`
//   - If bool:    `bool: true`
//   - If Shape:   `shape with area X`    (use the Shape interface!)
//   - Otherwise:  `unknown type`

// ─────────────────────────────────────────────────────────────────────────────
// SECTION 4: Stringer — a real interface from the standard library
// ─────────────────────────────────────────────────────────────────────────────
//
// The `fmt` package defines:
//   type Stringer interface {
//       String() string
//   }
//
// If your type implements String() string, fmt.Println uses it automatically.
// You already used this in exercise 03! This is how Go's standard library
// uses interfaces — it defines small, focused interfaces that you satisfy implicitly.

// TODO: Add a `String() string` method to both Circle and Rectangle
// that returns something like:
//   "Circle(r=5.00)"
//   "Rectangle(4.00 x 3.00)"
// Then verify that fmt.Println uses your String() method.

func main() {
	// TODO: Create a Circle and Rectangle, then call printShapeInfo on each.

	// TODO: Build a []Shape slice with a mix of circles and rectangles,
	// call totalArea and print the result.

	// TODO: Call describe() with a string, int, bool, and a Shape.

	fmt.Println("Exercise 04 complete!")
}
