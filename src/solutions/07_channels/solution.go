package main

import (
	"fmt"
	"sync"
	"time"
)

func ping(ch chan string) {
	ch <- "ping"
}

func generate(nums ...int) <-chan int {
	ch := make(chan int)
	go func() {
		for _, n := range nums {
			ch <- n
		}
		close(ch)
	}()
	return ch
}

func merge(ch1, ch2 <-chan string) <-chan string {
	out := make(chan string)
	var wg sync.WaitGroup

	forward := func(ch <-chan string) {
		defer wg.Done()
		for v := range ch {
			out <- v
		}
	}

	wg.Add(2)
	go forward(ch1)
	go forward(ch2)

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

func ticker(done <-chan struct{}, interval time.Duration) {
	for {
		select {
		case <-done:
			fmt.Println("ticker stopping")
			return
		default:
			fmt.Println("tick")
			time.Sleep(interval)
		}
	}
}

func main() {
	fmt.Println("=== Section 1: Unbuffered channel ===")
	ch := make(chan string)
	go ping(ch)
	msg := <-ch
	fmt.Println("received:", msg)

	fmt.Println("\n=== Section 2: Buffered channel ===")
	buf := make(chan int, 3)
	buf <- 10
	buf <- 20
	buf <- 30
	fmt.Println(<-buf, <-buf, <-buf)

	fmt.Println("\n=== Section 3: Range over channel ===")
	for n := range generate(2, 4, 6, 8, 10) {
		fmt.Println(n)
	}

	fmt.Println("\n=== Section 4: Select / merge ===")
	a := make(chan string, 3)
	b := make(chan string, 3)
	a <- "from A1"
	a <- "from A2"
	b <- "from B1"
	close(a)
	close(b)
	for v := range merge(a, b) {
		fmt.Println(v)
	}

	fmt.Println("\n=== Section 5: Done channel ===")
	done := make(chan struct{})
	go ticker(done, 200*time.Millisecond)
	time.Sleep(700 * time.Millisecond)
	close(done)
	time.Sleep(100 * time.Millisecond) // let stopping message print

	fmt.Println("\nExercise 07 complete!")
}
