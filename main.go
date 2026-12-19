package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"

	"github.com/Aruzhan-2511/assignment1/bank"
	"github.com/Aruzhan-2511/assignment1/company"
	"github.com/Aruzhan-2511/assignment1/library"
	"github.com/Aruzhan-2511/assignment1/shapes"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	account := &bank.BankAccount{
		AccountNumber: "ACC001",
		HolderName:    "Aruzhan",
		Balance:       0,
	}
	for {
		fmt.Println("==== Assignment 1 =====")
		fmt.Println("1. Library Management System")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("5. Exit")
		fmt.Println("Enter your choice: ")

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
			library.RunMenu(scanner)
		case 2:
			shapes.Run()
		case 3:
			company.Run()
		case 4:
			bank.RunMenu(scanner, account)
		case 5:
			return
		default:
			fmt.Println("Invalid choice")
		}
	}
}
