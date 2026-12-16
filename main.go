package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/rzxmiko/assignment1/bank"
	"github.com/rzxmiko/assignment1/company"
	"github.com/rzxmiko/assignment1/library"
	"github.com/rzxmiko/assignment1/shapes"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	l := library.NewLibrary()
	account := bank.NewBankAccount("KZ009", "Dilara")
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
			shapes.Run()
		case "3":
			company.Run()
		case "4":
			account.Menu(scanner)
		case "0":
			return
		default:
			fmt.Println("Invalid choice. Please select a valid option.")
		}
	}
}
