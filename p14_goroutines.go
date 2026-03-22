package main

import "fmt"

// Function to perform task
func worker(num int, ch chan int) {

	// Simulate work (calculate square)
	result := num * num

	// Send result to channel
	ch <- result
}

func main() {

	numbers := []int{2, 4, 6, 8}

	// Create channel
	ch := make(chan int)

	// Start goroutines
	for i := 0; i < len(numbers); i++ {
		go worker(numbers[i], ch)
	}

	// Receive results
	fmt.Println("Results:")
	for i := 0; i < len(numbers); i++ {
		result := <-ch // receive from channel
		fmt.Println(result)
	}
}
