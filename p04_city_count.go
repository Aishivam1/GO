package main

import "fmt"

func main() {

	// Array to store city names of students
	var cities [12]string

	// Input: take city names
	fmt.Println("Enter commuting city of 12 students:")

	for i := 0; i < 12; i++ {
		fmt.Printf("Student %d: ", i+1)
		fmt.Scan(&cities[i])
	}

	// Map to count number of students per city
	cityCount := make(map[string]int)

	// Count logic
	for i := 0; i < 12; i++ {
		city := cities[i]
		cityCount[city]++ // increase count
	}

	// Output result
	fmt.Println("\nCity\tTotal Commuting Students")

	for city, count := range cityCount {
		fmt.Printf("%s\t%d\n", city, count)
	}
}
