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

type Product struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Price     float64   `json:"price"`
	InStock   bool      `json:"in_stock"`
	Tags      []string  `json:"tags,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

var sampleJSON = `{
  "id": 99,
  "name": "Mechanical Keyboard",
  "price": 149.99,
  "in_stock": true,
  "tags": ["tech", "input"],
  "created_at": "2024-01-15T10:30:00Z"
}`

func marshalDemo() {
	p := Product{
		ID:        1,
		Name:      "Wireless Mouse",
		Price:     29.99,
		InStock:   true,
		Tags:      []string{"tech", "peripherals"},
		CreatedAt: time.Now(),
	}

	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		fmt.Println("marshal error:", err)
		return
	}
	fmt.Println("Marshalled:")
	fmt.Println(string(data))

	var p2 Product
	if err := json.Unmarshal([]byte(sampleJSON), &p2); err != nil {
		fmt.Println("unmarshal error:", err)
		return
	}
	fmt.Printf("Unmarshalled: %+v\n", p2)
}

func writeProducts(path string, products []Product) error {
	data, err := json.MarshalIndent(products, "", "  ")
	if err != nil {
		return fmt.Errorf("writeProducts: marshal: %w", err)
	}
	return os.WriteFile(path, data, 0644)
}

func readProducts(path string) ([]Product, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("readProducts: read: %w", err)
	}
	var products []Product
	if err := json.Unmarshal(data, &products); err != nil {
		return nil, fmt.Errorf("readProducts: unmarshal: %w", err)
	}
	return products, nil
}

func readLines(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var lines []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines, scanner.Err()
}

type Todo struct {
	UserID    int    `json:"userId"`
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

func fetchJSON(url string, target any) error {
	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("fetchJSON: get: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("fetchJSON: unexpected status %d", resp.StatusCode)
	}

	return json.NewDecoder(resp.Body).Decode(target)
}

func productsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodGet:
		products := []Product{
			{ID: 1, Name: "Keyboard", Price: 99.99, InStock: true},
			{ID: 2, Name: "Monitor", Price: 399.99, InStock: false},
		}
		json.NewEncoder(w).Encode(products)

	case http.MethodPost:
		var p Product
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			http.Error(w, "invalid body", http.StatusBadRequest)
			return
		}
		fmt.Printf("server received product: %+v\n", p)
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(p)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func startServer() {
	http.HandleFunc("/products", productsHandler)
	go http.ListenAndServe(":8080", nil)
	time.Sleep(50 * time.Millisecond)
	fmt.Println("Server running at http://localhost:8080")
}

const publicAPIURL = "https://jsonplaceholder.typicode.com/todos/1"

var _ = io.ReadAll
var _ = strings.TrimSpace

func main() {
	fmt.Println("=== Section 1: JSON ===")
	marshalDemo()

	fmt.Println("\n=== Section 2: File I/O ===")
	products := []Product{
		{ID: 1, Name: "Keyboard", Price: 99.99, InStock: true, Tags: []string{"tech"}, CreatedAt: time.Now()},
		{ID: 2, Name: "Desk Lamp", Price: 35.00, InStock: true, CreatedAt: time.Now()},
	}
	if err := writeProducts("products.json", products); err != nil {
		fmt.Println("write error:", err)
	}
	loaded, err := readProducts("products.json")
	if err != nil {
		fmt.Println("read error:", err)
	} else {
		for _, p := range loaded {
			fmt.Printf("  %+v\n", p)
		}
	}

	fmt.Println("\n=== Section 3: HTTP Client ===")
	var todo Todo
	if err := fetchJSON(publicAPIURL, &todo); err != nil {
		fmt.Println("fetch error:", err)
	} else {
		fmt.Printf("todo: %+v\n", todo)
	}

	fmt.Println("\n=== Section 4: HTTP Server ===")
	startServer()
	time.Sleep(30 * time.Second)

	fmt.Println("Exercise 08 complete!")
}
