package bank

import (
	"bufio"
	"fmt"
	"strconv"
)

func (b *BankAccount) Menu(scanner *bufio.Scanner) {
	for {
		fmt.Println("1. Deposit")
		fmt.Println("2. Withdraw")
		fmt.Println("3. Balance")
		fmt.Println("4. Transaction history")
		fmt.Println("0. Back")

		scanner.Scan()
		choice := scanner.Text()

		switch choice {
		case "1":
			fmt.Print("Amount: ")
			scanner.Scan()
			amount, err := strconv.ParseFloat(scanner.Text(), 64)
			if err != nil {
				fmt.Println("Error: invalid number")
				continue
			}
			err = b.Deposit(amount)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Deposit successful.")
			}
		case "2":
			fmt.Print("Amount: ")
			scanner.Scan()
			amount, err := strconv.ParseFloat(scanner.Text(), 64)
			if err != nil {
				fmt.Println("Error: invalid number")
				continue
			}
			err = b.Withdraw(amount)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Withdraw successful.")
			}
		case "3":
			fmt.Printf("Balance: %.2f\n", b.GetBalance())
		case "4":
			for _, t := range b.Transactions {
				fmt.Println(t)
			}
		case "0":
			return
		default:
			fmt.Println("Invalid choice. Please select a valid option.")
		}
	}
}
