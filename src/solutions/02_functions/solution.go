package main

import (
	"fmt"
	"strings"
)

func add(a, b int) int {
	return a + b
}

func greet(name string) string {
	return "Hello, " + name + "!"
}

func minMax(nums []int) (int, int) {
	min, max := nums[0], nums[0]
	for _, n := range nums[1:] {
		if n < min {
			min = n
		}
		if n > max {
			max = n
		}
	}
	return min, max
}

func initials(fullName string) (first, last string) {
	parts := strings.Split(fullName, " ")
	first = string(parts[0][0])
	last = string(parts[len(parts)-1][0])
	return
}

func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

func makeCounter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

func withDefer() {
	fmt.Println("start")
	defer fmt.Println("cleanup")
	fmt.Println("end")
}

func main() {
	fmt.Println(add(3, 4))
	fmt.Println(greet("Gopher"))

	min, max := minMax([]int{3, 1, 4, 1, 5, 9, 2, 6})
	fmt.Printf("min=%d max=%d\n", min, max)

	first, last := initials("John Doe")
	fmt.Printf("Initials: %s.%s.\n", first, last)

	fmt.Println(sum(1, 2, 3, 4, 5))

	counter := makeCounter()
	fmt.Println(counter(), counter(), counter())

	withDefer()

	fmt.Println("Exercise 02 complete!")
}
