package main

import "fmt"

func main() {
	// Section 1
	name := "Alice"
	age := 30
	isLearning := true
	fmt.Printf("Name: %s, Age: %d, Learning: %t\n", name, age, isLearning)

	// Section 2
	x := 42
	y := float64(x)
	fmt.Printf("int: %d, float64: %.2f\n", x, y)

	// Section 3
	const MaxItems = 100
	fmt.Println("MaxItems:", MaxItems)

	// Section 4
	if age >= 18 {
		fmt.Println("adult")
	} else {
		fmt.Println("minor")
	}

	// Section 5
	for i := 1; i <= 5; i++ {
		fmt.Println(i)
	}

	languages := []string{"Go", "C#", "TypeScript"}
	for i, lang := range languages {
		fmt.Printf("%d: %s\n", i, lang)
	}

	// Section 6
	day := "Saturday"
	switch day {
	case "Saturday", "Sunday":
		fmt.Println(day, "is a weekend")
	default:
		fmt.Println(day, "is a weekday")
	}

	fmt.Println("Exercise 01 complete!")
}
