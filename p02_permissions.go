package main

import "fmt"

// Define constants for permissions
const (
	READ    = 4 // 100
	WRITE   = 2 // 010
	EXECUTE = 1 // 001
)

// Function to display permissions
func showPermissions(p int) {
	fmt.Print("Permissions: ")

	if p&READ != 0 {
		fmt.Print("Read ")
	}
	if p&WRITE != 0 {
		fmt.Print("Write ")
	}
	if p&EXECUTE != 0 {
		fmt.Print("Execute ")
	}
	fmt.Println()
}

func main() {

	var permission int

	// Assign permission using bitwise OR
	permission = READ | WRITE // 4 | 2 = 6

	fmt.Println("Initial Permission Value:", permission)
	showPermissions(permission)

	// Add Execute permission using OR
	permission = permission | EXECUTE
	fmt.Println("\nAfter Adding Execute:")
	fmt.Println("Permission Value:", permission)
	showPermissions(permission)

	// Remove Write permission using AND NOT (&^)
	permission = permission &^ WRITE
	fmt.Println("\nAfter Removing Write:")
	fmt.Println("Permission Value:", permission)
	showPermissions(permission)

	// Check if Read permission exists
	if permission&READ != 0 {
		fmt.Println("\nRead permission is ENABLED")
	} else {
		fmt.Println("\nRead permission is DISABLED")
	}
}
