# Assignment 1: Go Basics

This project contains four Go packages:

- `library` — library book management
- `shapes` — shapes, areas, and perimeters
- `company` — employee management
- `bank` — bank account simulation

## Run

From the project folder, run:

```powershell
go run .
```

Choose an item from the main menu:

```text
1 - Library, 2 - Shapes, 3 - Company, 4 - Bank, 0 - Exit
```

## Sample sessions

### 1. Library

```text
> 1
1 Add, 2 Borrow, 3 Return, 4 List available, 0 Back
> 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Book added
> 2
ID: B1
Book borrowed
> 0
```

### 2. Shapes

```text
> 2
Type: shapes.Rectangle
Area: 12.00
Perimeter: 14.00

Type: shapes.Circle
Area: 3.14
Perimeter: 6.28

Type: shapes.Square
Area: 4.00
Perimeter: 8.00

Type: shapes.Triangle
Area: 6.00
Perimeter: 12.00
```

### 3. Company

```text
> 3
1 Add full time employeer, 2 Add part time employeer, 3 List available, 0 Back
> 1
ID: 1
Name: Alex
Salary: 500000
employee added successfully
> 3
Id : 1
Name :Alex
Salary :500000.00
> 0
```

### 4. Bank

```text
> 4
1 Deposit, 2 Withdraw, 3 Balance, 4 Transaction history, 0 Back
> 1
Enter deposit amount: 1000
Deposit successful!
> 2
Enter withdrawal amount: 300
Withdrawal successful!
> 3
Balance: 700.00
> 0
```
