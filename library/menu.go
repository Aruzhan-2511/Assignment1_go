package library

import "fmt"

func RunMenu() {
	lib := NewLibrary()
	for {
		fmt.Println("==== Library Management System =====")
		fmt.Println("1. Add book")
		fmt.Println("2. Borrow book")
		fmt.Println("3. Return book")
		fmt.Println("4. List available books")
		fmt.Println("5. Exit")
		var choice int
		fmt.Print("Enter your choice: ")
		fmt.Scan(&choice)
		switch choice {
		case 1:
			var id, title, author string
			fmt.Print("Enter book ID: ")
			fmt.Scan(&id)
			fmt.Print("Enter book title: ")
			fmt.Scan(&title)
			fmt.Print("Enter book author: ")
			fmt.Scan(&author)
			book := Book{
				ID:         id,
				Title:      title,
				Author:     author,
				IsBorrowed: false,
			}
			err := lib.AddBook(book)
			if err != nil {
				fmt.Print(err)
			} else {
				fmt.Println("Book added")
			}
		case 2:
			var id string
			fmt.Print("Enter book ID: ")
			fmt.Scan(&id)
			err := lib.BorrowBook(id)
			if err != nil {
				fmt.Print(err)
			} else {
				fmt.Println("Book borrowed")
			}
		case 3:
			var id string
			fmt.Print("Enter book ID: ")
			fmt.Scan(&id)
			err := lib.ReturnBook(id)
			if err != nil {
				fmt.Print(err)
			} else {
				fmt.Println("Book returned")
			}
		case 4:
			fmt.Println("List available books")
		case 5:
			return
		default:
			fmt.Println("Invalid choice")
		}
	}
}
