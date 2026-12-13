package main

import "fmt"

func main() {
	for {
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Exit")

		var choice string
		fmt.Scan(&choice)
		fmt.Println("You selected:", choice)

		switch choice {
		case "1":
			fmt.Println("Library")
		case "2":
			fmt.Println("Shapes")
		case "3":
			fmt.Println("Company")
		case "4":
			fmt.Println("Bank")
		case "0":
			fmt.Println("Exit")
			return
		default:
			fmt.Println("Invalid choice. Please select a valid option.")
		}
	}
}
