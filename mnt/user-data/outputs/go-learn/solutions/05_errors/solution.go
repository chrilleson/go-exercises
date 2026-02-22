package main

import (
	"errors"
	"fmt"
	"strconv"
)

var ErrDivisionByZero = errors.New("division by zero")

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, ErrDivisionByZero
	}
	return a / b, nil
}

func parseAge(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("parseAge: invalid number %q: %w", s, err)
	}
	if n < 0 {
		return 0, errors.New("age cannot be negative")
	}
	return n, nil
}

type NotFoundError struct {
	Resource string
	ID       int
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("%s with id %d not found", e.Resource, e.ID)
}

func findUser(id int) (string, error) {
	switch id {
	case 1:
		return "Alice", nil
	case 2:
		return "Bob", nil
	default:
		return "", &NotFoundError{Resource: "user", ID: id}
	}
}

func readFile(path string) error {
	if path == "" {
		return errors.New("path is empty")
	}
	return nil
}

func loadConfig(path string) error {
	if err := readFile(path); err != nil {
		return fmt.Errorf("loadConfig: %w", err)
	}
	return nil
}

func main() {
	// divide
	result, err := divide(10, 2)
	if err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Println("10/2 =", result)
	}

	_, err = divide(10, 0)
	if errors.Is(err, ErrDivisionByZero) {
		fmt.Println("caught division by zero sentinel")
	}

	// parseAge
	for _, s := range []string{"25", "-1", "abc"} {
		age, err := parseAge(s)
		if err != nil {
			fmt.Printf("parseAge(%q) error: %v\n", s, err)
		} else {
			fmt.Printf("parseAge(%q) = %d\n", s, age)
		}
	}

	// findUser
	for _, id := range []int{1, 2, 99} {
		user, err := findUser(id)
		if err != nil {
			var nfe *NotFoundError
			if errors.As(err, &nfe) {
				fmt.Printf("not found: resource=%s id=%d\n", nfe.Resource, nfe.ID)
			}
		} else {
			fmt.Printf("found user: %s\n", user)
		}
	}

	// loadConfig
	err = loadConfig("")
	fmt.Println("loadConfig error:", err)
	fmt.Println("unwrapped:", errors.Unwrap(err))

	fmt.Println("Exercise 05 complete!")
}
