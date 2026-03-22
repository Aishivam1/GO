package main

import "fmt"

// Custom error structure
type DivideError struct {
	message string
}

// Implement Error() method (required for error interface)
func (e DivideError) Error() string {
	return e.message
}

// Function for division
func divide(a float64, b float64) (float64, error) {

	// Check divide by zero
	if b == 0 {
		return 0, DivideError{"Cannot divide by zero"}
	}

	return a / b, nil
}

func main() {

	var num1, num2 float64

	// Input
	fmt.Print("Enter first number: ")
	fmt.Scan(&num1)

	fmt.Print("Enter second number: ")
	fmt.Scan(&num2)

	// Call function
	result, err := divide(num1, num2)

	// Handle error
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Result:", result)
	}
}
