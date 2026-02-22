// Exercise 07 — Channels
//
// Channels are typed pipes that goroutines use to send and receive values.
// They're Go's primary way to communicate between goroutines safely —
// the mantra: "Don't communicate by sharing memory; share memory by communicating."
//
// Mental model:
//   ch <- value     → send (blocks until someone receives, unless buffered)
//   value := <-ch   → receive (blocks until someone sends)
//
// C# analogy: System.Threading.Channels.Channel<T>  or  BlockingCollection<T>
// TS analogy: There's no direct equivalent — closest is an async queue / EventEmitter
//
// Run this exercise:
//   go run ./exercises/07_channels/

package main

import (
	"fmt"
	"time"
)

// ─────────────────────────────────────────────────────────────────────────────
// SECTION 1: Unbuffered channels
// ─────────────────────────────────────────────────────────────────────────────
//
// make(chan T) creates an unbuffered channel.
// A send blocks until a receiver is ready, and vice versa.
// This enforces synchronisation — useful for signalling.
//
//   ch := make(chan int)
//   go func() { ch <- 42 }()    // sender goroutine
//   v := <-ch                   // main blocks here until value arrives
//   fmt.Println(v)              // 42

// TODO: Write a function `ping(ch chan string)` that sends the string "ping" on ch.

// TODO: In main (Section 1), create an unbuffered string channel,
// launch ping() as a goroutine, receive from the channel, and print what you got.

// ─────────────────────────────────────────────────────────────────────────────
// SECTION 2: Buffered channels
// ─────────────────────────────────────────────────────────────────────────────
//
// make(chan T, n) creates a buffered channel with capacity n.
// Sends don't block until the buffer is full.
// Receives don't block as long as there's a value in the buffer.
//
//   ch := make(chan int, 3)
//   ch <- 1    // doesn't block
//   ch <- 2    // doesn't block
//   ch <- 3    // doesn't block
//   ch <- 4    // BLOCKS — buffer full

// TODO: Create a buffered channel with capacity 3.
// Send three values into it without using goroutines (it won't block).
// Receive and print all three.

// ─────────────────────────────────────────────────────────────────────────────
// SECTION 3: Ranging over a channel / closing
// ─────────────────────────────────────────────────────────────────────────────
//
// close(ch) signals that no more values will be sent.
// A `range` loop over a channel reads until it's closed — like IEnumerable/AsyncEnumerable.
//
//   for v := range ch {
//       fmt.Println(v)   // reads until ch is closed
//   }
//
// Rules:
//   - Only the SENDER should close — closing from the receiver side panics.
//   - Sending on a closed channel panics.
//   - Receiving from a closed channel returns the zero value immediately.
//
// Check if a channel is closed:
//   v, ok := <-ch    // ok is false when closed and drained

// TODO: Write a function `generate(nums ...int) <-chan int` that:
//   - Creates a channel
//   - Launches a goroutine that sends each num into it, then closes it
//   - Returns the channel (read-only via <-chan int)
//
// In main, call generate(2, 4, 6, 8, 10) and range over the result.

// ─────────────────────────────────────────────────────────────────────────────
// SECTION 4: Select — multiplexing channels
// ─────────────────────────────────────────────────────────────────────────────
//
// `select` waits on multiple channel operations simultaneously.
// Like a switch, but for channels. It picks whichever case is ready first.
// If multiple are ready, it picks randomly.
//
//   select {
//   case msg := <-ch1:
//       fmt.Println("from ch1:", msg)
//   case msg := <-ch2:
//       fmt.Println("from ch2:", msg)
//   case <-time.After(1 * time.Second):
//       fmt.Println("timed out")
//   }
//
// C# equivalent: await Task.WhenAny(...)
// TS equivalent: Promise.race([...])

// TODO: Write a function `merge(ch1, ch2 <-chan string) <-chan string` that:
//   - Creates an output channel
//   - Launches a goroutine that uses select in a loop to forward messages from
//     either ch1 or ch2 to the output channel
//   - Closes the output channel when both inputs are closed
//
// Hint: track a counter of how many inputs are done, or use a WaitGroup.
//       Detecting a closed channel in select: `case v, ok := <-ch1: if !ok { ... }`

var _ = time.Second // remove once you use time

// ─────────────────────────────────────────────────────────────────────────────
// SECTION 5: Done channel — cancellation pattern
// ─────────────────────────────────────────────────────────────────────────────
//
// A common pattern: use a channel to signal cancellation to a goroutine.
// Closing the done channel broadcasts to ALL receivers simultaneously.
//
//   done := make(chan struct{})   // struct{} uses zero bytes
//   go worker(done)
//   time.Sleep(500 * time.Millisecond)
//   close(done)    // signals the worker to stop
//
//   func worker(done <-chan struct{}) {
//       for {
//           select {
//           case <-done:
//               fmt.Println("worker stopping")
//               return
//           default:
//               // do work
//           }
//       }
//   }
//
// Note: In production code, use context.Context instead of raw done channels.
//       It's the standard cancellation mechanism in Go (like CancellationToken in C#).

// TODO: Write a `ticker(done <-chan struct{}, interval time.Duration)` function that:
//   - Prints "tick" every `interval` using time.Sleep
//   - Stops when it receives on the done channel (via select)
//
// In main, launch it as a goroutine, let it run for 3 ticks, then close done and
// wait briefly to see the "stopping" message.

func main() {
	fmt.Println("=== Section 1: Unbuffered channel ===")
	// TODO

	fmt.Println("\n=== Section 2: Buffered channel ===")
	// TODO

	fmt.Println("\n=== Section 3: Range over channel ===")
	// TODO

	fmt.Println("\n=== Section 4: Select / merge ===")
	// TODO: Create two string channels, send a few values into each (as goroutines),
	// merge them, and range over the merged output.

	fmt.Println("\n=== Section 5: Done channel ===")
	// TODO

	fmt.Println("\nExercise 07 complete!")
}
