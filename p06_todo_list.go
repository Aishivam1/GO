package main

import "fmt"

func main() {

	// Slice to store tasks (dynamic size)
	tasks := []string{}

	var choice int
	var task string
	var index int

	for {

		// Menu
		fmt.Println("\n--- TO-DO LIST MENU ---")
		fmt.Println("1. Add Task")
		fmt.Println("2. Remove Task")
		fmt.Println("3. Show Tasks")
		fmt.Println("4. Exit")
		fmt.Print("Enter your choice: ")
		fmt.Scan(&choice)

		switch choice {

		case 1:
			// Add Task
			fmt.Print("Enter task: ")
			fmt.Scan(&task)

			tasks = append(tasks, task) // add to slice
			fmt.Println("Task added!")

		case 2:
			// Remove Task
			fmt.Print("Enter task index to remove: ")
			fmt.Scan(&index)

			// Check valid index
			if index >= 0 && index < len(tasks) {
				// Remove element using slicing
				tasks = append(tasks[:index], tasks[index+1:]...)
				fmt.Println("Task removed!")
			} else {
				fmt.Println("Invalid index")
			}

		case 3:
			// Display Tasks
			fmt.Println("\nYour Tasks:")
			if len(tasks) == 0 {
				fmt.Println("No tasks available")
			} else {
				for i, t := range tasks {
					fmt.Printf("%d. %s\n", i, t)
				}
			}

		case 4:
			fmt.Println("Exiting program...")
			return

		default:
			fmt.Println("Invalid choice")
		}
	}
}
