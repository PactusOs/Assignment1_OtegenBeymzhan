1. Library use map[string]Book because the book ID is used as key, which allow to find needed book. I can check quickly whether a book with that ID already exists. BankAccount uses a slice to store transactions, because they should be kept in the order in, which they were added. Replacing the library's map with a slice would make searching slower and easier to use map. Replacing the transaction slice with a map would make it harder to preserve and display the transaction history in order.

2. They use pointer receivers because they need to modify the actual bank account. With a pointer receiver, changes in the balance and transaction history are saved in the original structure. If a value receiver is used, the method will operate on a copy of the account, so the new balance will not be saved in the original object.

3. The Employee interface contains a GetDetails() method that returns a string and implemented in both the FullTimeEmployee and PartTimeEmployee structures. Every structure has its own implementation of this method and employee information will  return in different formats. The ListEmployees() method iterates through the employees and calls GetDetails(), so Go automatically uses the dispatch mechanism appropriate for each employee's type.
4. if we want to display books in the order they were added, I would add an extra slice of book IDs to the Library structure. When a new book is added, its ID should also be appended to this slice. In ListAvailableBooks(), I would iterate through BookIDs, instead of directly iterating through the map. For each ID, the program can get the book from the map and add it to the result ONLY if it is not borrowed. In this way, the map is still used for fast book lookup, when the slice maintains the insertion order.
5. i didnt have feedback about my assignment, so I describe my own code review. I checked the book addition, borrowing, and returning logic, including AI for finding errors and bugs in code. Maybe we will have a problem with length of ID's in book, but i think its not will be a problem. Perhaps I would separate methods, functions, and menus into separate folders for code readability and order, but perhaps this would complicate the structure.

## Checkpoint – week 2 practice, 20.12.2026

Beymzhan, SE-2528. On my own (no partner): I wrote my answers first and checked them against my own code.

### Summary

- Ping-pong: answered 6 card(s) (✓ 4, ~ 0, ✗ 2), in writing.
- Bug forecast (on my own): 3 of 3 symptoms forecast right.
- Change race: Withdrawal limit – 3/3 tests in 0:40.
- Recall: 5 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note                                         |
| --- | -------------------- | ------ | -------------------------------------------- |
| 1   | go run, menu, go vet | Passed | i ran this commands and i see correct answer |
| 2   | Library errors       | Passed | i ran this commands and i see correct answer |
| 3   | Shapes 3-4-5         | Passed | i ran this commands and i see correct answer |
| 4   | Bank edge cases      | Passed | i ran this commands and i see correct answer |

- The clearest name, and why: Menu - back menu for choice
- The least clear name, and why: The least clear name, and why: NewestBankAccount–Newest is unnecessary compared to standard NewBankAccount.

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

| Card                    | Req. | Topic                 | Result | My prediction or written answer                                                                                                                                                                                                                                                                                                                            | Did what A1 asks |
| ----------------------- | ---- | --------------------- | ------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------- |
| Zero and minus          | B2   | Errors and edge cases | ✓      | amount>0 == error and amount>0 == error                                                                                                                                                                                                                                                                                                                    | yes              |
| go vet                  | P2   | Packages and names    | ✓      | nothing                                                                                                                                                                                                                                                                                                                                                    | –                |
| Why a map, why a slice? | L2   | Maps                  | ✗      | In library/library.go, BorrowBook finds a book with lib.Books[id] in one step, while a slice would need a loop over all books to find B7. In bank/bank.go, Deposit uses append on Transactions, which keeps operations in the order they happened. A map would print the history in random order, so the slice fits the bank and the map fits the library. | –                |
| Remove one star         | B2   | Pointer receivers     | ✗      | If you remove the * from Deposit in bank/bank.go, the method will receive a copy of BankAccount, not the account itself. The line a.Balance += amount will only modify this copy, and it will disappear after the function exits.                                                                                                                          | –                |
| Which GetDetails?       | C5   | Interfaces            | ✓      | In company/company.go, the Employees map stores values ​​of the Employee interface type, which has one method, GetDetails(). Both FullTimeEmployee and PartTimeEmployee have their own implementation of this method, so in the ListEmployees loop, I call c.Employees[id].GetDetails()                                                                    | –                |
| Overdraft               | B3   | Errors and edge cases | ✓      | When I withdraw 150 from a balance of 100, Withdraw in bank/bank.go first checks Amount and then compares amount > a.Balance . The condition is true, so the method returns the error "No money! balance is 100.00, need 150.00" and exits before the balance changes.                                                                                     | –                |

### Bug forecast – on my own

| Bug          | My forecast                                                                                                                                                                                              | What I saw                                                                                                                                                                                                                                                                              | Result |
| ------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| Lost side    | It will still compile and pass go vet, but in the Shapes menu the triangle's perimeter will be too small (only SideA + SideB, missing SideC).                                                            | go run . compiled and ran without errors, and go vet ./... printed nothing (passed)                                                                                                                                                                                                     | ✓      |
| History lies | It will still compile and pass go vet, but in the Bank menu, a failed Withdraw (insufficient funds) will leave the balance unchanged while wrongly adding a "withdraw" entry to the transaction history. | go run . compiled and ran without errors, and go vet ./... printed nothing (passed). In the Bank menu, withdrawing more than the balance returned an insufficient funds error and left the balance unchanged, but it still wrongly added a "withdraw" entry to the transaction history. | ✓      |
| Wrong door   | It will still compile and pass go vet, but in the main menu, choosing option 2 will open Company instead of Shapes, and choosing option 3 will open Shapes instead of Company.                           | go run . compiled and ran without errors, and go vet ./... printed nothing (passed). In the main menu, choosing option 2 opened Company instead of Shapes, and choosing option 3 opened Shapes instead of Company.                                                                      | ✓      |

### Recall – my code from memory

| Question                                                                       | My answer                                                    | Result |
| ------------------------------------------------------------------------------ | ------------------------------------------------------------ | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | Transactions []Transaction                                   | ✓      |
| The exact error message when you borrow a book that does not exist.            | no books %s found                                            | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | Deposit, Withdraw, GetBalance                                | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | strings.TrimPrefix(fmt.Sprintf("%T", s), "shapes.")          | ✓      |
| Key type and value type of the map in Company.                                 | map[uint64]Employee (key type: uint64, value type: Employee) | ✓      |

### To revise before the Defence Quiz

- Maps – Lecture 1: comma ok, nil map, iteration order is not fixed.
- Pointer receivers – Lecture 2: value receiver = copy, pointer receiver = the original.

### What I changed after the checkpoint

(Write it here after you fix things, then commit.)


