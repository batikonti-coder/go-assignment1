# Assignment 1 – Go Basics

Bogdat Batyrkhan

## How to run

```
cd assignment1
go run .
```

Check: `go vet ./...`

## Structure

- `main.go` – main menu and the menus of all exercises
- `library/` – Book, Library (map), AddBook, BorrowBook, ReturnBook, ListAvailableBooks
- `shapes/` – Shape interface, Rectangle, Circle, Square, Triangle
- `company/` – Employee interface, FullTimeEmployee, PartTimeEmployee, Company (map)
- `bank/` – BankAccount, Deposit, Withdraw, GetBalance, transactions (slice)

## Sample sessions

### 1. Library
```
=== Library ===
1. Add book  2. Borrow  3. Return  4. List available  0. Back
> 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Book added.
> 1
ID: B1
Title: X
Author: Y
Error: book with ID B1 already exists
> 2
ID: B7
Error: book B7 not found
> 4
B1 | The Go Programming Language | Donovan
```

### 2. Shapes
```
Rectangle  area:  12.00  perimeter:  14.00
Circle     area:   3.14  perimeter:   6.28
Square     area:   4.00  perimeter:   8.00
Triangle   area:   6.00  perimeter:  12.00
```

### 3. Company
```
Error: employee with ID 1 already exists
Full-time: 1 Aruzhan, salary 450000.00
Part-time: 2 Dias, 2500.00 per hour, 60.0 hours
```

### 4. Bank
```
> 1
Amount: 0
Error: amount must be greater than 0
> 2
Amount: 500
Error: not enough money
> 1
Amount: 1000
Done.
> 2
Amount: 300
Done.
> 3
Balance: 700.00
> 4
deposit 1000.00
withdraw 300.00
```
