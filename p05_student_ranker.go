package main

import "fmt"

// Structure to store student data
type Student struct {
	eno   int
	name  string
	marks [6]float64
	total float64
	per   float64
}

// Function to find ranker student
func findRanker(students []Student) {

	maxPer := -1.0
	rankerIndex := 0

	// Calculate total & percentage
	for i := 0; i < len(students); i++ {

		sum := 0.0

		// Calculate total marks of 6 subjects
		for j := 0; j < 6; j++ {
			sum += students[i].marks[j]
		}

		students[i].total = sum
		students[i].per = sum / 6

		// Find highest percentage
		if students[i].per > maxPer {
			maxPer = students[i].per
			rankerIndex = i
		}
	}

	// Display ranker details
	fmt.Println("\n--- Ranker Student ---")
	fmt.Println("Enrollment No:", students[rankerIndex].eno)
	fmt.Println("Name:", students[rankerIndex].name)
	fmt.Println("Total Marks:", students[rankerIndex].total)
	fmt.Println("Percentage:", students[rankerIndex].per)
}

func main() {

	var students [5]Student

	// Input data
	for i := 0; i < 5; i++ {

		fmt.Printf("\nEnter details of Student %d\n", i+1)

		fmt.Print("Enrollment No: ")
		fmt.Scan(&students[i].eno)

		fmt.Print("Name: ")
		fmt.Scan(&students[i].name)

		fmt.Println("Enter marks of 6 subjects:")
		for j := 0; j < 6; j++ {
			fmt.Printf("Subject %d: ", j+1)
			fmt.Scan(&students[i].marks[j])
		}
	}

	// Call function (passing structure array)
	findRanker(students[:]) // convert array to slice
}
