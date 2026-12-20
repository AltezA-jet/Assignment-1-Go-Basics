# Checkpoint – week 2 practice, 20.12.2026

Temujin, SE-2518. On my own (no partner): I wrote my answers first and checked them against my own code.

### Summary

- Ping-pong: answered 6 card(s) (✓ 2, ~ 1, ✗ 3), in writing.
- Bug forecast (on my own): 3 of 3 symptoms forecast right.
- Change race: How many are out? – 3/3 tests in 4:25.
- Recall: 5 of 5 answers about my code exactly right.

### Official check (A1 handout)

Not done yet.

### Fix before Sunday 23:59

Nothing found in class.

### Ping-pong cards I answered

| Card                  | Req. | Topic                 | Result | My prediction or written answer                                                                                                                                                                                                                                                                                                                                                                                                                                        | Did what A1 asks |
| --------------------- | ---- | --------------------- | ------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------- |
| Lowercase it          | P1   | Packages and names    | ✓      | library\menu.go:21:9: undefined: NewLibrary if we name var by lowercase it will be blocked from usage outside of this file                                                                                                                                                                                                                                                                                                                                             | yes              |
| Who prints the error? | L4   | Errors and edge cases | ✓      | func (l \*Library) BorrowBook(id string) error { book, exists := l.books[id] if !exists { return fmt.Errorf("book %s not found", id) } if book.IsBorrowed{ return fmt.Errorf("book %s is already borrowed", id) } book.IsBorrowed= true l.books[id]= book return nil } created in func and printed in the menu id := readLine(reader) err := lib.BorrowBook(id) if err !=nil{ fmt.Println("ERROR :",err) } else { fmt.Println("Book borrowed") } bcs caller handels it | yes              |
| go vet                | P2   | Packages and names    | ✗      | go vet will run the code line by line and stop on incorrect line                                                                                                                                                                                                                                                                                                                                                                                                       | yes              |
| x = append(x, …)      | B5   | Slices and append     | ✗      | it because x its variable like index to understand what did appended into slice to let program know                                                                                                                                                                                                                                                                                                                                                                    | yes              |
| Same list twice?      | L6   | Maps                  | ✗      | when we adding it stored like in array where every iyem got it own index that why it prints in the same order                                                                                                                                                                                                                                                                                                                                                          | yes              |
| 3-4-5                 | S2   | Interfaces            | ~      | type.Triangle Area : 6.00 Perimeter :12.00                                                                                                                                                                                                                                                                                                                                                                                                                             | yes              |

### Bug forecast – on my own

| Bug              | My forecast                                                                                                                                                                                                                                                                                                                            | What I saw                                                                                                                                                                                                                                                        | Result |
| ---------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| Zero sneaks in   | programm will work normally but error is little bit incorrect and we can deposit 0 which will not change the balance we can se this action in 4 bank and deposist 1                                                                                                                                                                    | My forecast was right: in 4 - Bank -> 1 Deposit, the program allowed me to deposit 0 without an error, did not change the balance, and added a 0 entry to the transaction history. go vet ./... printed nothing."                                                 | ✓      |
| Upside-down list | Instead of listing available (not borrowed) books, the program will list already borrowed books (or an inverted set depending on library state). It will still compile and pass go vet, and I will see it in the menu action for listing available books (equivalent to ListAvailableBooks).                                           | Both go vet ./... and go run . succeeded with no errors or warnings. In the menu action for listing available books, the output was inverted—it printed the already-borrowed books instead of the available ones (or showed an empty list if none were borrowed). | ✓      |
| Lost side        | Dropping t.SideC from the triangle's Perimeter calculation will make the program return the sum of only two sides instead of all three, so the reported perimeter will be too small (still compiling and passing go vet). I will see this in the menu action that computes or prints a triangle's perimeter (equivalent to Perimeter). | Both go vet ./... and go run . completed with no errors or warnings. In the menu action for the triangle's perimeter, the printed value dropped from the full three-side sum to the sum of the remaining two sides                                                | ✓      |

### Recall – my code from memory

| Question                                                                       | My answer                                          | Result |
| ------------------------------------------------------------------------------ | -------------------------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | Transactions []Transaction                         | ✓      |
| The exact error message when you borrow a book that does not exist.            | book %s not found                                  | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | Deposit, Withdraw, GetBalance, TransactionHistory. | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | fmt.Printf("Type: %T\n", s)                        | ✓      |
| Key type and value type of the map in Company.                                 | map[uint64]Employee: uint64, Employee.             | ✓      |

### To revise before the Defence Quiz

- Slices and append – Lecture 1: append returns the new slice – always assign it.
- Packages and names – Lecture 1: capital letter = exported; one package main.

### What I changed after the checkpoint
