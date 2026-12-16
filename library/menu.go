package library

import (
	"bufio"
	"fmt"
)

func (l *Library) Menu(scanner *bufio.Scanner) {
	for {
		fmt.Println("1. Add")
		fmt.Println("2. Borrow")
		fmt.Println("3. Return")
		fmt.Println("4. List available")
		fmt.Println("0. Back")

		scanner.Scan()
		choice := scanner.Text()

		switch choice {
		case "1":
			fmt.Print("ID:")
			scanner.Scan()
			id := scanner.Text()

			fmt.Print("Title: ")
			scanner.Scan()
			title := scanner.Text()

			fmt.Print("Author: ")
			scanner.Scan()
			author := scanner.Text()

			book := Book{ID: id, Title: title, Author: author}
			err := l.AddBook(book)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added.")
			}
		case "2":
			fmt.Print("ID:")
			scanner.Scan()
			id := scanner.Text()

			err := l.BorrowBook(id)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book borrowed.")
			}
		case "3":
			fmt.Print("ID:")
			scanner.Scan()
			id := scanner.Text()

			err := l.ReturnBook(id)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book returned.")
			}
		case "4":
			books := l.ListAvailableBooks()
			for _, book := range books {
				fmt.Println(book.ID, book.Title, book.Author)
			}
		case "0":
			return
		default:
			fmt.Println("Invalid choice. Please select a valid option.")
		}
	}
}
