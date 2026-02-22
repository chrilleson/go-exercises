package main

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64      { return math.Pi * c.Radius * c.Radius }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.Radius }
func (c Circle) String() string     { return fmt.Sprintf("Circle(r=%.2f)", c.Radius) }

type Rectangle struct {
	Width, Height float64
}

func (r Rectangle) Area() float64      { return r.Width * r.Height }
func (r Rectangle) Perimeter() float64 { return 2 * (r.Width + r.Height) }
func (r Rectangle) String() string {
	return fmt.Sprintf("Rectangle(%.2f x %.2f)", r.Width, r.Height)
}

func printShapeInfo(s Shape) {
	fmt.Printf("%v — area=%.2f, perimeter=%.2f\n", s, s.Area(), s.Perimeter())
}

func totalArea(shapes []Shape) float64 {
	total := 0.0
	for _, s := range shapes {
		total += s.Area()
	}
	return total
}

func describe(x any) {
	switch v := x.(type) {
	case string:
		fmt.Printf("string: %q (length %d)\n", v, len(v))
	case int:
		fmt.Printf("int: %d\n", v)
	case bool:
		fmt.Printf("bool: %t\n", v)
	case Shape:
		fmt.Printf("shape with area %.2f\n", v.Area())
	default:
		fmt.Println("unknown type")
	}
}

func main() {
	c := Circle{Radius: 5}
	r := Rectangle{Width: 4, Height: 3}

	printShapeInfo(c)
	printShapeInfo(r)

	shapes := []Shape{c, r, Circle{Radius: 2}}
	fmt.Printf("Total area: %.2f\n", totalArea(shapes))

	describe("hello")
	describe(42)
	describe(true)
	describe(c)
	describe(3.14)

	fmt.Println("Exercise 04 complete!")
}
