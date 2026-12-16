package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/rzxmiko/assignment1/library"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	l := library.NewLibrary()
	for {
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Exit")

		scanner.Scan()
		choice := scanner.Text()

		switch choice {
		case "1":
			l.Menu(scanner)
		case "2":
			fmt.Println("Shapes")
		case "3":
			fmt.Println("Company")
		case "4":
			fmt.Println("Bank")
		case "0":
			return
		default:
			fmt.Println("Invalid choice. Please select a valid option.")
		}
	}
}
