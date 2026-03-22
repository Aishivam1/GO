package main

import "fmt"

func main() {

	// Map to store word and definition
	dictionary := make(map[string]string)

	var choice int
	var word, meaning string

	for {

		// Menu
		fmt.Println("\n--- DICTIONARY MENU ---")
		fmt.Println("1. Add Word")
		fmt.Println("2. Search Word")
		fmt.Println("3. Display All")
		fmt.Println("4. Exit")
		fmt.Print("Enter choice: ")
		fmt.Scan(&choice)

		switch choice {

		case 1:
			// Add new word
			fmt.Print("Enter word: ")
			fmt.Scan(&word)

			fmt.Print("Enter meaning: ")
			fmt.Scan(&meaning)

			dictionary[word] = meaning
			fmt.Println("Word added successfully!")

		case 2:
			// Search word
			fmt.Print("Enter word to search: ")
			fmt.Scan(&word)

			meaning, found := dictionary[word]

			if found {
				fmt.Println("Meaning:", meaning)
			} else {
				fmt.Println("Word not found")
			}

		case 3:
			// Display all words
			fmt.Println("\nDictionary:")
			if len(dictionary) == 0 {
				fmt.Println("No words available")
			} else {
				for w, m := range dictionary {
					fmt.Println(w, ":", m)
				}
			}

		case 4:
			fmt.Println("Exiting...")
			return

		default:
			fmt.Println("Invalid choice")
		}
	}
}
