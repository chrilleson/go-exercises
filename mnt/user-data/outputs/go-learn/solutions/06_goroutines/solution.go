package main

import (
	"fmt"
	"sync"
	"time"
)

func printAfter(label string, delay time.Duration) {
	time.Sleep(delay)
	fmt.Printf("[%s] done after %v\n", label, delay)
}

func runWorkers(n int) {
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			fmt.Printf("worker %d started\n", id)
			time.Sleep(time.Duration(50*id) * time.Millisecond)
			fmt.Printf("worker %d done\n", id)
		}(i)
	}
	wg.Wait()
	fmt.Println("all workers done")
}

func closureGotcha() {
	var wg sync.WaitGroup

	fmt.Println("BUGGY (may print same value multiple times):")
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			fmt.Println(" buggy:", i) // captures variable i, not the value
		}()
	}
	wg.Wait()

	fmt.Println("FIXED (correct — passes value as argument):")
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			fmt.Println(" fixed:", id)
		}(i)
	}
	wg.Wait()
}

func safeCounter() {
	var mu sync.Mutex
	var wg sync.WaitGroup
	counter := 0

	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 100 {
				mu.Lock()
				counter++
				mu.Unlock()
			}
		}()
	}

	wg.Wait()
	fmt.Println("final count:", counter) // should be 10000
}

func main() {
	fmt.Println("=== Section 1: Basic goroutines ===")
	go printAfter("alpha", 300*time.Millisecond)
	go printAfter("beta", 100*time.Millisecond)
	go printAfter("gamma", 200*time.Millisecond)
	time.Sleep(500 * time.Millisecond)

	fmt.Println("\n=== Section 2: WaitGroup ===")
	runWorkers(5)

	fmt.Println("\n=== Section 3: Closure gotcha ===")
	closureGotcha()

	fmt.Println("\n=== Section 4: Mutex ===")
	safeCounter()

	fmt.Println("\nExercise 06 complete!")
}
