# Design decisions

## 1. Books and transactions

In `library/library.go`, each book has a unique ID, so `BorrowBook` can find it directly in `map[string]Book`. With a slice, it would need to check books one by one. In `bank/bank.go`, `Deposit` and `Withdraw` append each successful operation to `Transactions`. This slice keeps even two equal deposits in the order they happened. A loop over a map would not guarantee that order.

## 2. Changing the balance

In `bank/bank.go`, `Deposit` uses a pointer to change the original `BankAccount`. A test on a separate copy started with a balance of 0.00 and added 1000.00. With the pointer, `GetBalance` returned 1000.00 and the history showed the deposit. With a value receiver, only a copy changed, so the balance stayed at 0.00 and the history was empty.

## 3. Two employee types

In `company/company.go`, the `Employee` interface requires `GetDetails() string`. Both `FullTimeEmployee` and `PartTimeEmployee` have this method, so both fit in the same `map[uint64]Employee`. In the loop, `ListEmployees` calls `GetDetails` on each employee. Go uses the method of the stored type, so Anna's line shows a monthly salary and Ali's shows an hourly rate and hours worked. The loop needs no type check.

## 4. Listing books in the order added

The map in `library/library.go` does not keep a fixed order. I would add an `order []string` field to `Library` and keep the map for quick access. After all checks pass, `AddBook` would append the new ID to `order` once. Then `ListAvailableBooks` would follow that slice, look up each book in the map and skip borrowed books. A returned book would appear in its original place.

## Checkpoint – week 2 practice, 19.12.2026

Alua, SE-2509. Reviewer: Assiya.

### Summary

- Ping-pong: answered 3 card(s) (✓ 3, ~ 0, ✗ 0), asked or judged 3.
- Sabotage: found the bug in 6:06, 0 hint(s) – Wrong key.
- Change race: Hexagon – 3/3 tests in 4:47.
- Recall: 4 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note |
| --- | -------------------- | ------ | ---- |
| 1   | go run, menu, go vet | Passed | –    |
| 2   | Library errors       | Passed | –    |
| 3   | Shapes 3-4-5         | Passed | –    |
| 4   | Bank edge cases      | Passed | –    |

- The clearest name, and why: IsBorrowed: i really like this name because it reads like a simple yes or no question and makes the conditions easy to understand
- The least clear name, and why: full and part: the code is easy to follow, but I would rename them to fullTime and partTime to make the employee types clearer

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

| Card                          | Req. | Topic                 | Result | My prediction                                     | Did what A1 asks |
| ----------------------------- | ---- | --------------------- | ------ | ------------------------------------------------- | ---------------- |
| The star that does not matter | L3   | Pointer receivers     | ✓      | –                                                 | yes              |
| A book that is not there      | L4   | Errors and edge cases | ✓      | Error: Book not found Error: book is not borrowed | yes              |
| Same employee twice           | C4   | Maps                  | ✓      | Error: employee with ID 1 already exists          | yes              |

### Recall – my code from memory

| Question                                                                       | My answer                                                  | Result |
| ------------------------------------------------------------------------------ | ---------------------------------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | Transactions []string                                      | ✓      |
| The exact error message when you borrow a book that does not exist.            | Book not found                                             | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | Deposit and Withdraw                                       | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | I used a slice of names and print names[i] inside the loop | ✓      |
| Key type and value type of the map in Company.                                 | Key type is uint64. Value type is employee                 | ~      |

### To revise before the Defence Quiz

- Nothing marked weak today.

### What I changed after the checkpoint

Assiya said the names `full` and `part` could be clearer. I renamed them to `fullTime` and `partTime` in `ShowEmployees` in `company/company.go`. I ran the Company menu again and checked that it still showed the same details for Anna and Ali.
