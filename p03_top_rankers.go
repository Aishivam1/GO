package main

import "fmt"

func main() {

	var marks [10]float64

	// Input: Take percentages of 10 students
	fmt.Println("Enter percentages of 10 students:")

	for i := 0; i < 10; i++ {
		fmt.Printf("Student %d: ", i+1)
		fmt.Scan(&marks[i])
	}

	// Assume first two values initially
	first := -1.0  // highest
	second := -1.0 // second highest

	// Loop to find first and second highest
	for i := 0; i < 10; i++ {

		// If current marks are greater than first
		if marks[i] > first {
			second = first   // old first becomes second
			first = marks[i] // update first
		} else if marks[i] > second && marks[i] != first {
			// Update second only if less than first and greater than second
			second = marks[i]
		}
	}

	// Output results
	fmt.Println("\nFirst Rank (Highest %):", first)
	fmt.Println("Second Rank:", second)
}
