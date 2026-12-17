## Checkpoint – week 2 practice, 17.12.2026

Dilara, SE-2506. On my own (no partner): I wrote my answers first and checked them against my own code.

### Summary

- Ping-pong: answered 6 card(s) (✓ 2, ~ 2, ✗ 2), in writing.
- Bug forecast (on my own): 2 of 3 symptoms forecast right.
- Change race: Hexagon – 3/3 tests in 2:00.
- Recall: 3 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note                                                                                                                                                                                                 |
| --- | -------------------- | ------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1   | go run, menu, go vet | Passed | Ran go run . checked the menu exited with 0 and ran go vet ./... prints nothing                                                                                                                      |
| 2   | Library errors       | Passed | add book with id b1 it accepts it. then again try to add book with id b1 it prints Error: book with ID B1 already exists. then borrow x9 Error: book with ID X9 does not exist                       |
| 3   | Shapes 3-4-5         | Passed | prints shapes.Triangle area: 6.00 perimeter: 12.00                                                                                                                                                   |
| 4   | Bank edge cases      | Passed | deposit 0 prints Error: deposit amount must be positive, then add amount 100 and try to withdraw 150 prints Error: insufficient funds: balance is 100.00, then checked the history Deposited: 100.00 |

- The clearest name, and why: ListAvailableBooks  clearly shows it returns available books
- The least clear name, and why: e in for _, e := range c.Employees –single-letter variable, only clear from loop context that it's an employee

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

| Card                          | Req. | Topic                 | Result | My prediction or written answer                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | Did what A1 asks |
| ----------------------------- | ---- | --------------------- | ------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------- |
| One loop, four shapes         | S3   | Interfaces            | ✗      | func Run() { list := []Shape{ Rectangle{Width: 3, Height: 4}, Circle{Radius: 1}, Square{Side: 2}, Triangle{SideA: 3, SideB: 4, SideC: 5}, Rectangle{Width: 5, Height: 6}, } for _, s := range list { fmt.Printf("%T area: %.2f perimeter: %.2f\n", s, s.Area(), s.Perimeter()) } } so we have the shape list when we put all of our shapes with their parameters and we can add or change the parameters and we have the loop for which is list one by one all this shapes and print its area and perimeter                                                                                                             | yes              |
| Remove one star               | B2   | Pointer receivers     | ~      | func (b *BankAccount) Deposit(amount float64) error { if amount <= 0 { return fmt.Errorf("deposit amount must be positive") } b.Balance += amount b.Transactions = append(b.Transactions, fmt.Sprintf("Deposited: %.2f", amount)) return nil } its like a link and we can take values from bankaccount struct. If we remove the "*" from Deposit in <deposit_file.go>, it works on a copy so we can't take the values and can't change and check the deposit properly — when we call deposit in bank/menu.go where we have the menu and choose the option, depositing 50 won't update the original balance as expected. | yes              |
| 3-4-5                         | S2   | Interfaces            | ✓      | shapes.Triangle area: 6.00 perimeter: 12.00                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | yes              |
| x = append(x, …)              | B5   | Slices and append     | ✗      | In bank/bank.go we have functions like Deposit and Withdraw with	b.Transactions = append(b.Transactions, fmt.Sprintf("Deposited: %.2f", amount)) return nil so it adds a new slice and returns it, and we save its value in b.Transactions                                                                                                                                                                                                                                                                                                                                                                              | yes              |
| The star that does not matter | L3   | Pointer receivers     | ~      | In library/library.go we have AddBook with l.Books[b.ID] = b and return nil. If we remove * from AddBook and call it and list books (for example in library/menu.go or the list function), adding and listing two books will probably still work because l.Books is a map, so the map reference still points to the same data even on a copy.                                                                                                                                                                                                                                                                           | yes              |
| A book that is not there      | L4   | Errors and edge cases | ✓      | Error: book with ID X9 does not exist Error: book with ID 1 is not borrowed                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | –                |

### Bug forecast – on my own

| Bug            | My forecast                                                                                                                                                              | What I saw                                                                                                                     | Result |
| -------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------ | ------ |
| Zero sneaks in | if I change <= to < when I enter 0 in Deposit it will not give an error and it will work like a normal deposit                                                           | go vet ./... had no errors and when i choose deposit and enter 0 it prints Deposit successful.                                 | ✓      |
| Wrong key      | if i change b.ID to b.Title, when i add a book with the same title in Add, it will give an error, and two books with the same ID and different titles will both be added | go vet ./... had no errors, and in Add, two books with the same title (Lola) were added, while ID: 1 with Bibi replaced 1 Lola | ~      |
| Lost side      | if i remove one side in triangle perimeter, it will be smaller in Shapes                                                                                                 | go run . works and prints shapes.Triangle area: 1.15 perimeter: 7.00 go vet ./... had no errors                                | ✓      |

### Recall – my code from memory

| Question                                                                       | My answer                             | Result |
| ------------------------------------------------------------------------------ | ------------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | Transactions []string                 | ✓      |
| The exact error message when you borrow a book that does not exist.            | Error: Book with ID X9 does not exist | ~      |
| Which of your BankAccount methods have a pointer receiver?                     | Deposit, Withdraw                     | ~      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | use %T                                | ✓      |
| Key type and value type of the map in Company.                                 | uint64 and Employee                   | ✓      |

### To revise before the Defence Quiz

- Slices and append – Lecture 1: append returns the new slice – always assign it.
- Pointer receivers – Lecture 2: value receiver = copy, pointer receiver = the original.

### What I changed after the checkpoint

Did not change the code after the checkpoint because everything already works as expected; added this report to DECISIONS.md and committed.