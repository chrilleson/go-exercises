// Exercise 08 — Standard Library: JSON, Files, and HTTP
//
// Go's standard library is large and high quality — you can build production
// HTTP servers and handle JSON with zero external dependencies.
//
// This exercise covers the three most common real-world tasks:
//   1. encoding/json  — marshal/unmarshal JSON
//   2. os + bufio     — read/write files
//   3. net/http       — make HTTP requests AND serve an HTTP API
//
// Run this exercise:
//   go run ./exercises/08_stdlib/

package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// ─────────────────────────────────────────────────────────────────────────────
// SECTION 1: JSON marshalling / unmarshalling
// ─────────────────────────────────────────────────────────────────────────────
//
// Struct tags control how fields appear in JSON — like C# [JsonPropertyName] or
// TS class-transformer decorators.
//
//   type User struct {
//       Name      string    `json:"name"`
//       Age       int       `json:"age"`
//       CreatedAt time.Time `json:"created_at"`
//       Password  string    `json:"-"`           // omit from JSON entirely
//       Nickname  string    `json:"nickname,omitempty"` // omit if empty
//   }
//
//   json.Marshal(value)          → ([]byte, error)   — like JSON.stringify
//   json.Unmarshal(data, &value) → error             — like JSON.parse
//   json.MarshalIndent(v, "", "  ")  → pretty print

// TODO: Define a `Product` struct with:
//   - ID        int         `json:"id"`
//   - Name      string      `json:"name"`
//   - Price     float64     `json:"price"`
//   - InStock   bool        `json:"in_stock"`
//   - Tags      []string    `json:"tags,omitempty"`
//   - CreatedAt time.Time   `json:"created_at"`

// TODO: Write a function `marshalDemo()` that:
//   1. Creates a Product with some values
//   2. Marshals it to JSON and prints it (use MarshalIndent for readability)
//   3. Defines a JSON string and unmarshals it back into a Product
//   4. Prints the resulting struct

var sampleJSON = `{
  "id": 99,
  "name": "Mechanical Keyboard",
  "price": 149.99,
  "in_stock": true,
  "tags": ["tech", "input"],
  "created_at": "2024-01-15T10:30:00Z"
}`

// ─────────────────────────────────────────────────────────────────────────────
// SECTION 2: File I/O
// ─────────────────────────────────────────────────────────────────────────────
//
// os.WriteFile(path, data, perm) → error      — write entire file at once
// os.ReadFile(path)              → ([]byte, error) — read entire file at once
// os.Create(path)                → (*os.File, error) — create/truncate file
// os.Open(path)                  → (*os.File, error) — open for reading
//
// Always close files! Use defer:
//   f, err := os.Open("file.txt")
//   if err != nil { ... }
//   defer f.Close()
//
// bufio.NewScanner reads line by line — efficient for large files.
// bufio.NewWriter buffers writes for performance.

// TODO: Write a function `writeProducts(path string, products []Product) error` that:
//   - Marshals the products slice to indented JSON
//   - Writes it to the file at path using os.WriteFile
//   (Permissions: 0644 is standard for readable files)

// TODO: Write a function `readProducts(path string) ([]Product, error)` that:
//   - Reads the file contents with os.ReadFile
//   - Unmarshals the JSON into a []Product slice and returns it

// TODO: Write a function `readLines(path string) ([]string, error)` that:
//   - Opens a file with os.Open
//   - Uses bufio.NewScanner to read it line by line
//   - Returns a slice of non-empty lines
//   (This is for large files where you don't want to load everything into memory)

// ─────────────────────────────────────────────────────────────────────────────
// SECTION 3: HTTP client — making requests
// ─────────────────────────────────────────────────────────────────────────────
//
// http.Get(url)         → (*http.Response, error)  — simple GET
// http.Post(...)        → POST with body
// http.NewRequest(...)  → full control (method, headers, body)
//
// Always close the response body:
//   resp, err := http.Get(url)
//   if err != nil { ... }
//   defer resp.Body.Close()
//
//   body, err := io.ReadAll(resp.Body)

// TODO: Write a function `fetchJSON(url string, target any) error` that:
//   - Makes a GET request to url
//   - Checks resp.StatusCode — return an error if it's not 200
//   - Decodes the response body JSON directly into target using json.NewDecoder
//     (More efficient than reading all bytes then unmarshalling)
//   - Closes the body (defer!)

// We'll use this public test API:
const publicAPIURL = "https://jsonplaceholder.typicode.com/todos/1"

type Todo struct {
	UserID    int    `json:"userId"`
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

// ─────────────────────────────────────────────────────────────────────────────
// SECTION 4: HTTP server
// ─────────────────────────────────────────────────────────────────────────────
//
// net/http has a built-in server — no framework needed for simple APIs.
//
//   http.HandleFunc("/path", handlerFunc)
//   http.ListenAndServe(":8080", nil)
//
// A handler has the signature: func(w http.ResponseWriter, r *http.Request)
//   w  — you write the response to this (like HttpResponse in C#)
//   r  — the incoming request (like HttpRequest in C#)
//
// Common patterns:
//   w.Header().Set("Content-Type", "application/json")
//   w.WriteHeader(http.StatusNotFound)     // set status code
//   json.NewEncoder(w).Encode(value)       // write JSON directly to response
//   r.Method                               // "GET", "POST", etc.
//   r.URL.Query().Get("name")              // query param ?name=value

// TODO: Write a handler `productsHandler(w http.ResponseWriter, r *http.Request)` that:
//   - Responds to GET with a JSON array of 2–3 hardcoded products
//   - Sets Content-Type to "application/json"
//   - Responds to POST by reading and decoding the request body as a Product,
//     printing it to the server console, and returning 201 Created with the product as JSON
//   - Returns 405 Method Not Allowed for anything else

// TODO: Write a function `startServer()` that:
//   - Registers productsHandler at "/products"
//   - Starts the server on :8080 in a goroutine (so main doesn't block)
//   - Waits a moment then prints "Server running at http://localhost:8080"
//
// Test it with:
//   curl http://localhost:8080/products
//   curl -X POST http://localhost:8080/products -d '{"name":"Widget","price":9.99}' -H "Content-Type: application/json"

var _ = io.ReadAll          // remove once you use io
var _ = bufio.NewScanner    // remove once you use bufio
var _ = strings.TrimSpace   // remove once you use strings
var _ = time.Now            // remove once you use time

func main() {
	fmt.Println("=== Section 1: JSON ===")
	// TODO: Call marshalDemo()

	fmt.Println("\n=== Section 2: File I/O ===")
	// TODO: Create a slice of Products, write them to "products.json",
	// read them back and print each one.

	fmt.Println("\n=== Section 3: HTTP Client ===")
	// TODO: Call fetchJSON with publicAPIURL and a Todo struct, then print the result.
	// Note: This requires network access.

	fmt.Println("\n=== Section 4: HTTP Server ===")
	// TODO: Call startServer(), then keep main alive for a bit so you can test it:
	// time.Sleep(30 * time.Second)

	fmt.Println("Exercise 08 complete!")
}
