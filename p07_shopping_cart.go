package main

import "fmt"

// Product structure
type Product struct {
	name  string
	price float64
}

func main() {

	// Available products
	products := []Product{
		{"Pizza", 200},
		{"Burger", 120},
		{"Pasta", 150},
		{"Sandwich", 100},
	}

	// Cart (dynamic slice)
	cart := []Product{}

	var choice int
	var index int

	for {

		// Menu
		fmt.Println("\n--- ADD TO CART MENU ---")
		fmt.Println("1. Show Products")
		fmt.Println("2. Add to Cart")
		fmt.Println("3. Remove from Cart")
		fmt.Println("4. View Cart")
		fmt.Println("5. Exit")
		fmt.Print("Enter choice: ")
		fmt.Scan(&choice)

		switch choice {

		case 1:
			// Show products
			fmt.Println("\nAvailable Products:")
			for i := 0; i < len(products); i++ {
				fmt.Println(i, products[i].name, "-", products[i].price)
			}

		case 2:
			// Add to cart
			fmt.Print("Enter product index to add: ")
			fmt.Scan(&index)

			if index >= 0 && index < len(products) {
				cart = append(cart, products[index]) // add item
				fmt.Println("Item added to cart!")
			} else {
				fmt.Println("Invalid product index")
			}

		case 3:
			// Remove from cart
			fmt.Print("Enter cart index to remove: ")
			fmt.Scan(&index)

			if index >= 0 && index < len(cart) {
				cart = append(cart[:index], cart[index+1:]...)
				fmt.Println("Item removed from cart!")
			} else {
				fmt.Println("Invalid index")
			}

		case 4:
			// View cart
			fmt.Println("\nYour Cart:")
			if len(cart) == 0 {
				fmt.Println("Cart is empty")
			} else {
				total := 0.0
				for i := 0; i < len(cart); i++ {
					fmt.Println(i, cart[i].name, "-", cart[i].price)
					total += cart[i].price
				}
				fmt.Println("Total Amount: ₹", total)
			}

		case 5:
			fmt.Println("Thank you! Exiting...")
			return

		default:
			fmt.Println("Invalid choice")
		}
	}
}
