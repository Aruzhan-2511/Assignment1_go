## Checkpoint – week 2 practice, 19.12.2026

Aruzhan, SE-2511. Reviewer: Aidana.

### Summary

- Ping-pong: answered 2 card(s) (✓ 2, ~ 0, ✗ 0), asked or judged 3.
- Sabotage: found the bug in 1:36, 0 hint(s) – Zero sneaks in.
- Recall: 5 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note                                                              |
| --- | -------------------- | ------ | ----------------------------------------------------------------- |
| 1   | go run, menu, go vet | Passed | there is no 0 option, but instead of 0 , exit works with option 5 |
| 2   | Library errors       | Passed | –                                                                 |
| 3   | Shapes 3-4-5         | Passed | –                                                                 |
| 4   | Bank edge cases      | Passed | –                                                                 |

- The clearest name, and why: BorrowBook is clear because it directly describes the purpose of the method. It's easy to understand that this method allows a user to borrow a book from the library.
- The least clear name, and why: e1 and e2 are unclear because they don't describe what kind of employees they represent. Using fullTimeEmployee and partTimeEmployee would make the code more readable.

#### Requirements sweep

| ID  | Requirement                                                                       | Result | Note |
| --- | --------------------------------------------------------------------------------- | ------ | ---- |
| P1  | Four lowercase packages; only main.go has package main                            | OK     | –    |
| P2  | go run . works and go vet ./... is clean                                          | OK     | –    |
| L1  | Book has ID (string), Title, Author, IsBorrowed (bool)                            | OK     | –    |
| L2  | Library keeps a map[string]Book; NewLibrary() *Library makes the map              | OK     | –    |
| L3  | AddBook refuses a duplicate ID                                                    | OK     | –    |
| L4  | BorrowBook refuses a missing or already borrowed book                             | OK     | –    |
| L5  | ReturnBook refuses a missing or not borrowed book                                 | OK     | –    |
| L6  | ListAvailableBooks shows only books that are not borrowed                         | OK     | –    |
| L7  | Menu: Add, Borrow, Return, List available, Back                                   | OK     | –    |
| S1  | Shape interface with Area() and Perimeter() (float64)                             | OK     | –    |
| S2  | Rectangle, Circle, Square, Triangle implement Shape; triangle uses Heron          | OK     | –    |
| S3  | One []Shape loop prints type, area, perimeter with 2 decimals                     | OK     | –    |
| C1  | Employee interface with GetDetails() string                                       | OK     | –    |
| C2  | FullTimeEmployee and PartTimeEmployee both implement Employee                     | OK     | –    |
| C3  | Company keeps map[uint64]Employee; NewCompany() *Company                          | OK     | –    |
| C4  | AddEmployee refuses a duplicate ID                                                | OK     | –    |
| C5  | ListEmployees prints the details of every employee                                | OK     | –    |
| B1  | BankAccount has AccountNumber, HolderName, Balance (float64), a transaction slice | OK     | –    |
| B2  | Deposit refuses 0 and negative amounts                                            | OK     | –    |
| B3  | Withdraw refuses 0, negative and more than the balance                            | OK     | –    |
| B4  | GetBalance() returns the balance                                                  | OK     | –    |
| B5  | Only successful operations go into the history                                    | OK     | –    |
| B6  | Menu: Deposit, Withdraw, Balance, Transaction history, Back                       | OK     | –    |

### Fix before Sunday 23:59

Nothing found in class.

### Ping-pong cards I answered

| Card                     | Req. | Topic                 | Result | My prediction | Did what A1 asks |
| ------------------------ | ---- | --------------------- | ------ | ------------- | ---------------- |
| A book that is not there | L4   | Errors and edge cases | ✓      | x9            | yes              |
| Who prints the error?    | L4   | Errors and edge cases | ✓      | –             | –                |

### Recall – my code from memory

| Question                                                                       | My answer                                                   | Result |
| ------------------------------------------------------------------------------ | ----------------------------------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | Transactions []string                                       | ✓      |
| The exact error message when you borrow a book that does not exist.            | Book with ID %s does not exists                             | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | Deposit, Withdraw, GetBalance, ShowTransactions             | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | It uses %T in fmt.Printf() to print the type of each shape. | ✓      |
| Key type and value type of the map in Company.                                 | Key type: uint64.  Value type: Employee (interface).        | ✓      |

### To revise before the Defence Quiz

- Nothing marked weak today.

### What I changed after the checkpoint

After the checkpoint, I changed the exit and back options from 5 to 0 to make all menus consistent. I also renamed `e1` and `e2` to `fullTimeEmployee` and `partTimeEmployee` to make the code clearer and easier to understand.
