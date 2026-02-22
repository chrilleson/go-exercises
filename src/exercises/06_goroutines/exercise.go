// Exercise 06 — Goroutines
//
// A goroutine is a lightweight, concurrently executing function managed by the Go runtime.
// You launch one with the `go` keyword in front of a function call.
//
// Mental model for .NET / TS devs:
//   go doWork()   ≈   Task.Run(() => DoWork())   /   queueMicrotask(() => doWork())
//
// Key differences:
//   - Goroutines are NOT OS threads — the runtime multiplexes thousands of them onto
//     a small thread pool. A goroutine starts with ~2KB stack (vs 1MB for a C# thread).
//   - There is no async/await. Goroutines block at I/O automatically and the scheduler
//     runs other goroutines in the meantime — transparent to you.
//   - You coordinate goroutines using channels (next exercise) or sync primitives.
//
// Run this exercise:
//   go run ./exercises/06_goroutines/

package main

import (
	"fmt"
	"sync"
	"time"
)

// ─────────────────────────────────────────────────────────────────────────────
// SECTION 1: Launching goroutines
// ─────────────────────────────────────────────────────────────────────────────
//
// Just put `go` in front of a function call:
//   go fmt.Println("hello from goroutine")
//   go myFunc(arg1, arg2)
//
// The calling goroutine continues immediately — it does NOT wait.
// If main() exits, all goroutines are killed regardless of whether they finished.
// So you need a way to wait — that's what WaitGroup is for (Section 2).

func printAfter(label string, delay time.Duration) {
	time.Sleep(delay)
	fmt.Printf("[%s] done after %v\n", label, delay)
}

// TODO: In main, call printAfter three times AS GOROUTINES with different labels and delays.
// Then add a time.Sleep(1 * time.Second) at the end so main doesn't exit too early.
// Observe: they run concurrently, not in order.
//
// (We'll replace the hacky Sleep with a proper WaitGroup in Section 2.)

// ─────────────────────────────────────────────────────────────────────────────
// SECTION 2: WaitGroup — waiting for goroutines to finish
// ─────────────────────────────────────────────────────────────────────────────
//
// sync.WaitGroup is a counter. You:
//   wg.Add(1)       before launching a goroutine
//   wg.Done()       inside the goroutine when it finishes (use defer!)
//   wg.Wait()       to block until the counter reaches 0
//
// C# equivalent: Task.WhenAll(tasks)
// TS equivalent: await Promise.all(promises)

// TODO: Write a function `runWorkers(n int)` that:
//   1. Creates a sync.WaitGroup
//   2. Launches n goroutines, each printing "worker N started" and "worker N done"
//      with a small sleep in between (e.g. 50ms * worker_id)
//   3. Uses wg.Add / wg.Done (with defer) / wg.Wait correctly
//   4. Prints "all workers done" after Wait returns

// ─────────────────────────────────────────────────────────────────────────────
// SECTION 3: The closure-loop gotcha
// ─────────────────────────────────────────────────────────────────────────────
//
// This is a classic bug in Go (and JavaScript too):
//
//   for i := 0; i < 3; i++ {
//       go func() {
//           fmt.Println(i)   // BUG: all goroutines might see i=3 (the final value)
//       }()
//   }
//
// The goroutine captures the VARIABLE i, not its value at the time of launch.
// By the time goroutines run, the loop may have finished.
//
// Fix 1 — pass as argument (explicit capture):
//   go func(id int) {
//       fmt.Println(id)   // correct: id is a copy
//   }(i)
//
// Fix 2 — shadow the variable (less common):
//   i := i   // creates a new i scoped to this iteration
//   go func() { fmt.Println(i) }()
//
// Note: In Go 1.22+, loop variables are re-declared each iteration so Fix 1 is
// still the clearest and most portable approach.

// TODO: Write a function `closureGotcha()` that demonstrates BOTH the buggy version
// and the fixed version side by side. Use a WaitGroup and small sleeps so you
// can observe the difference.

// ─────────────────────────────────────────────────────────────────────────────
// SECTION 4: Mutex — protecting shared state
// ─────────────────────────────────────────────────────────────────────────────
//
// If multiple goroutines read/write the same variable, you have a data race.
// sync.Mutex provides mutual exclusion — like C# lock() or TS AsyncMutex.
//
//   var mu sync.Mutex
//   mu.Lock()
//   counter++        // only one goroutine at a time
//   mu.Unlock()
//
// Or use defer for safety:
//   mu.Lock()
//   defer mu.Unlock()
//
// Go has a built-in race detector! Run with: go run -race ./exercises/06_goroutines/
// Try it without the mutex to see the race condition reported.

// TODO: Write a function `safeCounter()` that:
//   - Creates a counter int and a sync.Mutex
//   - Launches 100 goroutines, each incrementing the counter 100 times (with mutex)
//   - Waits for all to finish
//   - Prints the final count (should be exactly 10000)
//
// Then try commenting out the mutex lines and running with -race to see the warning.

var _ = sync.Mutex{} // remove once you use sync

func main() {
	fmt.Println("=== Section 1: Basic goroutines ===")
	// TODO: Launch printAfter as goroutines

	fmt.Println("\n=== Section 2: WaitGroup ===")
	// TODO: Call runWorkers(5)

	fmt.Println("\n=== Section 3: Closure gotcha ===")
	// TODO: Call closureGotcha()

	fmt.Println("\n=== Section 4: Mutex ===")
	// TODO: Call safeCounter()

	fmt.Println("\nExercise 06 complete!")
}
