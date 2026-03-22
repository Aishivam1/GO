package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// Structure matching JSON
type Person struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func main() {

	// Step 1: Read JSON file
	file, err := os.ReadFile("data.json")
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	// Step 2: Convert JSON → Go struct
	var people []Person
	err = json.Unmarshal(file, &people)
	if err != nil {
		fmt.Println("Error parsing JSON:", err)
		return
	}

	// Step 3: Manipulate data (increase age by 1)
	for i := 0; i < len(people); i++ {
		people[i].Age += 1
	}

	// Step 4: Convert back to JSON
	updatedData, err := json.MarshalIndent(people, "", "  ")
	if err != nil {
		fmt.Println("Error converting to JSON:", err)
		return
	}

	// Step 5: Print updated JSON
	fmt.Println("Updated Data:")
	fmt.Println(string(updatedData))
}
