package main

import (
	"fmt"
	"sort"
)

// Function to calculate H-index
func calculateHIndex(citations []int) int {

	// Sort in descending order
	sort.Sort(sort.Reverse(sort.IntSlice(citations)))

	h := 0

	for i := 0; i < len(citations); i++ {
		if citations[i] >= i+1 {
			h = i + 1
		} else {
			break
		}
	}

	return h
}

func main() {

	citations := []int{}
	var choice, value int

	for {

		fmt.Println("\n--- H-INDEX MENU ---")
		fmt.Println("1. Add Citation")
		fmt.Println("2. View Citations")
		fmt.Println("3. Calculate H-Index")
		fmt.Println("4. Exit")
		fmt.Print("Enter choice: ")
		fmt.Scan(&choice)

		switch choice {

		case 1:
			// Add citation
			fmt.Print("Enter citation count: ")
			fmt.Scan(&value)
			citations = append(citations, value)
			fmt.Println("Citation added!")

		case 2:
			// Show citations
			fmt.Println("Citations:", citations)

		case 3:
			// Calculate H-index
			h := calculateHIndex(citations)
			fmt.Println("H-Index =", h)

		case 4:
			fmt.Println("Exiting...")
			return

		default:
			fmt.Println("Invalid choice")
		}
	}
}
