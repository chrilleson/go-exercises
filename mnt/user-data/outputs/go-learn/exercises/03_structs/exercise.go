// Exercise 03 — Structs, Methods, and Pointers
//
// Go has no classes. Instead you have:
//   - struct       → groups data (like a C# class without inheritance)
//   - methods      → functions attached to a struct
//   - embedding    → composition over inheritance
//
// Pointer basics (you need this for methods):
//   &x    → "address of x" — gives you a pointer (*T)
//   *p    → "dereference p" — gives you the value the pointer points to
//
//   p := &x       // p is *int, points to x
//   *p = 99       // changes x to 99 via the pointer
//
// Think of *T as C# `ref T` or a reference type.
// Value types (structs) are copied on assignment — pointer types share the same memory.
//
// Run this exercise:
//   go run ./exercises/03_structs/

package main

import "fmt"

// ─────────────────────────────────────────────────────────────────────────────
// SECTION 1: Defining a struct
// ─────────────────────────────────────────────────────────────────────────────
//
// type Name struct {
//     Field Type
// }
//
// Exported (public) fields start with uppercase.
// Unexported (private to package) fields start with lowercase.

// TODO: Define a struct called `Person` with fields:
//   - Name   string
//   - Age    int
//   - Email  string

// ─────────────────────────────────────────────────────────────────────────────
// SECTION 2: Methods
// ─────────────────────────────────────────────────────────────────────────────
//
// A method is a function with a "receiver" — the struct it belongs to.
//
//   func (p Person) Greet() string {        // value receiver — p is a copy
//       return "Hi, I'm " + p.Name
//   }
//
//   func (p *Person) Birthday() {           // pointer receiver — p is the real struct
//       p.Age++                             // modifies the original
//   }
//
// Rule of thumb:
//   Use pointer receiver (*T) when you need to mutate the struct, or for large structs.
//   Use value receiver (T) for read-only methods or tiny structs.
//   Be consistent within a type — don't mix both.

// TODO: Add a method `String() string` on Person (value receiver)
// that returns a formatted string like: "Alice (30) — alice@example.com"
// Note: naming it String() means fmt.Println will use it automatically — like C# ToString()

// TODO: Add a method `HaveBirthday()` on *Person (pointer receiver)
// that increments Age by 1.

// ─────────────────────────────────────────────────────────────────────────────
// SECTION 3: Constructor pattern
// ─────────────────────────────────────────────────────────────────────────────
//
// Go has no `new` keyword for structs (well, it has `new()` but it's rarely used).
// The idiomatic constructor is just a function named NewXxx that returns *T.
//
//   func NewPerson(name string, age int) *Person {
//       return &Person{Name: name, Age: age}
//   }
//
// Struct literal with named fields:
//   p := Person{Name: "Alice", Age: 30}   // unset fields get zero value
//   p := &Person{Name: "Alice"}           // returns a pointer

// TODO: Write a `NewPerson(name string, age int, email string) *Person` constructor.

// ─────────────────────────────────────────────────────────────────────────────
// SECTION 4: Embedding (composition)
// ─────────────────────────────────────────────────────────────────────────────
//
// Go has no inheritance. Instead, embed one struct in another.
// The embedded struct's fields and methods are "promoted" to the outer struct.
// This is like C# composition but with automatic field/method forwarding.
//
//   type Employee struct {
//       Person              // embedded — NOT a named field, just the type
//       Company string
//       Salary  float64
//   }
//
//   e := Employee{Person: Person{Name: "Bob", Age: 25}, Company: "Acme"}
//   fmt.Println(e.Name)      // promoted from Person — no e.Person.Name needed
//   fmt.Println(e.String())  // Person's String() method is promoted too

// TODO: Define an `Employee` struct that embeds `Person` and adds:
//   - Company  string
//   - Salary   float64

// TODO: Add a method `Describe() string` on Employee that returns something like:
//   "Alice works at Acme, earning 75000.00"
// Hint: You can call e.String() to reuse Person's formatter, or access e.Name directly.

func main() {
	// TODO: Create a Person using your constructor and print it.
	// p := NewPerson("Alice", 30, "alice@example.com")
	// fmt.Println(p)    // uses String() automatically
	// p.HaveBirthday()
	// fmt.Println(p)

	// TODO: Create an Employee and print its Describe() output.
	// e := Employee{
	//     Person:  *NewPerson("Bob", 28, "bob@acme.com"),
	//     Company: "Acme",
	//     Salary:  75000,
	// }
	// fmt.Println(e.Describe())
	// fmt.Println(e.Name)      // promoted field from embedded Person

	// TODO: Demonstrate that pointer receivers actually mutate:
	// p1 := NewPerson("Carol", 25, "carol@example.com")
	// p1.HaveBirthday()
	// fmt.Println(p1.Age) // should be 26

	fmt.Println("Exercise 03 complete!")
}
