package main

import (
	"fmt"
)

// Function to perform calculation
func calculate(num1 float64, num2 float64, operator string) float64 {

	// Switch case to decide operation
	switch operator {
	case "+":
		return num1 + num2

	case "-":
		return num1 - num2

	case "*":
		return num1 * num2

	case "/":
		// Check for division by zero
		if num2 != 0 {
			return num1 / num2
		} else {
			fmt.Println("Error: Cannot divide by zero")
			return 0
		}

	default:
		fmt.Println("Invalid operator")
		return 0
	}
}

func main() {

	var num1, num2 float64
	var operator string

	// Taking user input
	fmt.Println("Simple Calculator")
	fmt.Print("Enter first number: ")
	fmt.Scan(&num1)

	fmt.Print("Enter operator (+, -, *, /): ")
	fmt.Scan(&operator)

	fmt.Print("Enter second number: ")
	fmt.Scan(&num2)

	// Calling function
	result := calculate(num1, num2, operator)

	// Display result
	fmt.Println("Result:", result)
}
