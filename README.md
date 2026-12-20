# Assignment 1, Otegen Beimzhan

## How to Run
1. Open the project folder in terminal.
2. Run:

```bash
go run .
```
Requires Go 1.27.

## Main Menu
- `1` – Library
- `2` – Shapes
- `3` – Company
- `4` – Bank
- `0` – Back

## Exercise 1–Library

Allows to add, borrow, return and list available books.

**Example:**

```text
1. Add Book
ID: B1
Title: The Go Programming Language
Author: Kira
The Book has been planted

4. List Avaible
ID: B1 Title: The Go Programming Language Author: Kira

2. Borrow
Id of Book:
B1
Book borrowed
```

## Exercise 2–Shapes

Calculates the area and perimeter of four shapes

**Example:**

```text
Rectangle area: 12.00 perimeter: 14.00
Circle area: 3.14 perimeter: 6.28
Square area: 4.00 perimeter: 8.00
Triangle area: 6.00 perimeter: 12.00
```

## Exercise 3–Company

Stores full-time and part-time employees using the Employee interface.

**Example output:**

```text
Error! employee with ID: 2 exists
ID of femplo: 1, Name: Moana, Busy: fulltime, Monthly salary: 4990.00
ID of pemplo: 2, Name: Dr.Doom, Busy: part-time, Hourly rate: 19.00, Hours worked: 68.0, Paying: 1292.00
```

## Exercise 4–Bank

Allows users to deposit, withdraw, check balance and view transaction history.

**Example:**

```text
1. Deposit
Amount: 100
Deposited 100.00.

2. Withdraw
Amount: 30
Withdrew 30.00.

3. Balance
Balance: 70.00

4. Transaction history
1. Deposit 100.00
2. Withdraw 30.00
```

## Project Structure

```text
assignment1/
├── main.go
├── go.mod
├── library/
├── shapes/
├── company/
└── bank/
```

