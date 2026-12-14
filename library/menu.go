package library

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func RunMenu() {
	lib := NewLibrary()
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Println("==== Library Management System =====")
		fmt.Println("1. Add book")
		fmt.Println("2. Borrow book")
		fmt.Println("3. Return book")
		fmt.Println("4. List available books")
		fmt.Println("5. Exit")
		fmt.Print("Enter your choice: ")
		if !scanner.Scan() {
			return
		}
		choice, err := strconv.Atoi(scanner.Text())
		if err != nil {
			fmt.Println("Invalid choice")
			continue
		}
		switch choice {
		case 1:
			fmt.Print("Enter book ID: ")
			if !scanner.Scan() {
				return
			}
			id := scanner.Text()
			fmt.Print("Enter book title: ")
			if !scanner.Scan() {
				return
			}
			title := scanner.Text()
			fmt.Print("Enter book author: ")
			if !scanner.Scan() {
				return
			}
			author := scanner.Text()
			book := Book{
				ID:         id,
				Title:      title,
				Author:     author,
				IsBorrowed: false,
			}
			err := lib.AddBook(book)
			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Book added")
			}
		case 2:
			fmt.Print("Enter book ID: ")
			if !scanner.Scan() {
				return
			}
			id := scanner.Text()
			err := lib.BorrowBook(id)
			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Book borrowed")
			}
		case 3:
			fmt.Print("Enter book ID: ")
			if !scanner.Scan() {
				return
			}
			id := scanner.Text()
			err := lib.ReturnBook(id)
			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Book returned")
			}
		case 4:
			books := lib.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No available books")
			} else {
				fmt.Println("Available books:")
				for _, book := range books {
					fmt.Printf("ID: %s, Title: %s, Author: %s\n", book.ID, book.Title, book.Author)
				}
			}
		case 5:
			return
		default:
			fmt.Println("Invalid choice")
		}
	}
}
