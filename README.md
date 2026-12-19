# Assignment 1 – Go Basics

## Project Description

This project was developed for the Advanced Programming 1 course. It demonstrates the use of structs, methods, interfaces, maps, slices, pointers and error handling in Go.

## How to Run

1. Clone the repository.
2. Open the project folder in the terminal.
3. Run the following command:

```bash
go run .
```

Select an exercise from the main menu.

## Project Structure

- `main.go` — main menu
- `library/` — Library Management System
- `shapes/` — Shapes and Interfaces
- `company/` — Employee Management System
- `bank/` — Bank Account Simulation

## Exercise 1 – Library Management System

Allows users to add, borrow, return and list available books.

Example:

```text
ID: 1, 
Title: Pride and Prejudice, 
Author: Jane Austen
```

## Exercise 2 – Shapes and Interfaces

Calculates the area and perimeter of rectangles, circles, squares and triangles using the Shape interface.

Example:

```text
Rectangle Area: 12.00 Perimeter: 14.00
Circle Area: 3.14 Perimeter: 6.28
Square Area: 4.00 Perimeter: 8.00
Triangle Area: 6.00 Perimeter: 12.00
```

## Exercise 3 – Employee Management System

Stores full-time and part-time employees using the Employee interface and a map.

Example:

```text
Full Time employee ID: 1, Name: Aruzhan, MonthlySalary: 350000.00
Part time employee ID: 2, Name: Merei, Hourly Rate: 2500.00, Hours worked: 80.00, Salary: 200000.00
```

## Exercise 4 – Bank Account Simulation

Allows users to deposit money, withdraw money, check the balance and view transaction history.

Example:

```text
Enter deposit amount: 10000
Deposit successful

Enter withdrawal amount: 3000
Withdrawal successful

Balance: 7000.00

1. Deposit: 10000.00
2. Withdraw: 3000.00
```

## Testing

The project can be checked using:

```bash
go build ./...
go vet ./...
```
