# Assignment 1 – Go Basics

Advanced Programming 1. One Go module with four packages: `library`, `shapes`, `company` and `bank`. `main.go` shows the top-level menu.

## Packages

- `library` – books stored in a map: add, borrow, return, list available.
- `shapes` – `Shape` interface implemented by Rectangle, Circle, Square and Triangle.
- `company` – `Employee` interface implemented by full-time and part-time employees.
- `bank` – one bank account with deposit, withdraw, balance and transaction history.

## How to run

Make sure Go is installed. From the `assignment1` folder:

```
go run .
```

## Sample session

Full terminal output of one run (one session covering all four exercises):

```
PS C:\Users\user\OneDrive\Desktop\assignment1> go run .
1. Library
2. Shapes
3. Company
4. Bank
0. Exit
1
1. Add
2. Borrow
3. Return
4. List available
0. Back
1
ID:1
Title: New Year
Author: Dilara S
Book added.
1. Add
2. Borrow
3. Return
4. List available
0. Back
1
ID:1
Title: Rockstar
Author: Lili P
Error: book with ID 1 already exists
1. Add
2. Borrow
3. Return
4. List available
0. Back
2
ID: X9
Error: book with ID  X9 does not exist
1. Add
2. Borrow
3. Return
4. List available
0. Back
2
ID:1
Book borrowed.
1. Add
2. Borrow
3. Return
4. List available
0. Back
2
ID:1
Error: book with ID 1 is already borrowed
1. Add
2. Borrow
3. Return
4. List available
0. Back
3
ID:1
Book returned.
1. Add
2. Borrow
3. Return
4. List available
0. Back
4
1 New Year Dilara S
1. Add
2. Borrow
3. Return
4. List available
0. Back
0
1. Library
2. Shapes
3. Company
4. Bank
0. Exit
2
shapes.Rectangle area: 12.00 perimeter: 14.00
shapes.Circle area: 3.14 perimeter: 6.28
shapes.Square area: 4.00 perimeter: 8.00
shapes.Triangle area: 6.00 perimeter: 12.00
1. Library
2. Shapes
3. Company
4. Bank
0. Exit
3
Error: employee with ID 1 already exists
Full-time Employee - ID: 1, Name: Aida, Monthly Salary: 500000.00
Part-time Employee - ID: 2, Name: Timur, Hourly Rate: 2500.00, Hours Worked: 80.00
1. Library
2. Shapes
3. Company
4. Bank
0. Exit
4
1. Deposit
2. Withdraw
3. Balance
4. Transaction history
0. Back
1
Amount: 0
Error: deposit amount must be positive
1. Deposit
2. Withdraw
3. Balance
4. Transaction history
0. Back
1
Amount: 100
Deposit successful.
1. Deposit
2. Withdraw
3. Balance
4. Transaction history
0. Back
2
Amount: 150
Error: insufficient funds: balance is 100.00
1. Deposit
2. Withdraw
3. Balance
4. Transaction history
0. Back
3
Balance: 100.00
1. Deposit
2. Withdraw
3. Balance
4. Transaction history
0. Back
4
Deposited: 100.00
1. Deposit
2. Withdraw
3. Balance
4. Transaction history
0. Back
0
1. Library
2. Shapes
3. Company
4. Bank
0. Exit
0
PS C:\Users\user\OneDrive\Desktop\assignment1>
```

What this session shows:

- **Library:** adding a duplicate ID and borrowing a missing or already borrowed book give errors; after Return the book is listed again.
- **Shapes:** the 3-4-5 triangle has area 6.00 and perimeter 12.00.
- **Company:** a second employee with ID 1 is refused; both kinds of employee print their own details.
- **Bank:** a deposit of 0 and a withdrawal above the balance are refused; the history shows only the successful deposit.

I ran and tested all exercises myself.
