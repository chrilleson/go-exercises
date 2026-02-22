package main

import "fmt"

type Person struct {
	Name  string
	Age   int
	Email string
}

func (p Person) String() string {
	return fmt.Sprintf("%s (%d) — %s", p.Name, p.Age, p.Email)
}

func (p *Person) HaveBirthday() {
	p.Age++
}

func NewPerson(name string, age int, email string) *Person {
	return &Person{Name: name, Age: age, Email: email}
}

type Employee struct {
	Person
	Company string
	Salary  float64
}

func (e Employee) Describe() string {
	return fmt.Sprintf("%s works at %s, earning %.2f", e.Name, e.Company, e.Salary)
}

func main() {
	p := NewPerson("Alice", 30, "alice@example.com")
	fmt.Println(p)
	p.HaveBirthday()
	fmt.Println(p)

	e := Employee{
		Person:  *NewPerson("Bob", 28, "bob@acme.com"),
		Company: "Acme",
		Salary:  75000,
	}
	fmt.Println(e.Describe())
	fmt.Println(e.Name) // promoted field

	p1 := NewPerson("Carol", 25, "carol@example.com")
	p1.HaveBirthday()
	fmt.Println(p1.Age) // 26

	fmt.Println("Exercise 03 complete!")
}
