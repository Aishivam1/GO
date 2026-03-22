package main

import (
	"fmt"
	"sync"
)

// Global variable (resource)
var resource string

// Once object
var once sync.Once

// Initialization function
func initialize() {
	fmt.Println("Initializing resource...")
	resource = "Database Connection Established"
}

// Function to use resource
func useResource(wg *sync.WaitGroup, id int) {
	defer wg.Done()

	// Lazy initialization (runs only once)
	once.Do(initialize)

	// Use resource
	fmt.Println("Goroutine", id, "using:", resource)
}

func main() {

	var wg sync.WaitGroup

	// Multiple goroutines
	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go useResource(&wg, i)
	}

	wg.Wait()
}
