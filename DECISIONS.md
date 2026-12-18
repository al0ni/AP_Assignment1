# Design decisions

## 1. Books and transactions

In `library/library.go`, each book has a unique ID, so `BorrowBook` can find it directly in `map[string]Book`. With a slice, it would need to check books one by one. In `bank/bank.go`, `Deposit` and `Withdraw` append each successful operation to `Transactions`. This slice keeps even two equal deposits in the order they happened. A loop over a map would not guarantee that order.

## 2. Changing the balance

In `bank/bank.go`, `Deposit` uses a pointer to change the original `BankAccount`. A test on a separate copy started with a balance of 0.00 and added 1000.00. With the pointer, `GetBalance` returned 1000.00 and the history showed the deposit. With a value receiver, only a copy changed, so the balance stayed at 0.00 and the history was empty.

## 3. Two employee types

In `company/company.go`, the `Employee` interface requires `GetDetails() string`. Both `FullTimeEmployee` and `PartTimeEmployee` have this method, so both fit in the same `map[uint64]Employee`. In the loop, `ListEmployees` calls `GetDetails` on each employee. Go uses the method of the stored type, so Anna's line shows a monthly salary and Ali's shows an hourly rate and hours worked. The loop needs no type check.

## 4. Listing books in the order added

The map in `library/library.go` does not keep a fixed order. I would add an `order []string` field to `Library` and keep the map for quick access. After all checks pass, `AddBook` would append the new ID to `order` once. Then `ListAvailableBooks` would follow that slice, look up each book in the map and skip borrowed books. A returned book would appear in its original place.
