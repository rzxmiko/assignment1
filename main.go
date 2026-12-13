package main

import "fmt"

func main() {
	fmt.Println("1. Library")
	fmt.Println("2. Shapes")
	fmt.Println("3. Company")
	fmt.Println("4. Bank")
	fmt.Println("0. Exit")

	var choice string
	fmt.Scan(&choice)
	fmt.Println("You selected:", choice)
}
