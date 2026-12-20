package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/PactusOs/Assignment1_OtegenBeymzhan/bank"
	"github.com/PactusOs/Assignment1_OtegenBeymzhan/company"
	"github.com/PactusOs/Assignment1_OtegenBeymzhan/library"
	"github.com/PactusOs/Assignment1_OtegenBeymzhan/shapes"
)

var reader = bufio.NewReader(os.Stdin)

func Menu() int {
	for {
		fmt.Println("\n1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Back")
		var input string
		var n int
		input = readLine()
		var err error
		n, err = strconv.Atoi(input)
		if err == nil && (1 <= n && n <= 4) {
			return n

		}
		if err == nil && n == 0 {
			return 0
		}
		fmt.Println("Invalid choice.")
	}
}
func LibMenu() int {
	for {
		fmt.Println("\n1. Add Book")
		fmt.Println("2. Borrow")
		fmt.Println("3. Return")
		fmt.Println("4. List Avaible")
		fmt.Println("0. Back")
		var input string
		var n int
		input = readLine()
		var err error
		n, err = strconv.Atoi(input)
		if err == nil && (1 <= n && n <= 4) {
			return n
		}
		if err == nil && n == 0 {
			return 0
		}
		fmt.Println("Invalid choice.")
	}
}

func BankMenu() int {
	for {
		fmt.Println("\n1. Deposit")
		fmt.Println("2. Withdraw")
		fmt.Println("3. Balance")
		fmt.Println("4. Transaction history")
		fmt.Println("0. Back")
		var input string
		var n int
		input = readLine()
		var err error
		n, err = strconv.Atoi(input)
		if err == nil && (1 <= n && n <= 4) {
			return n
		}
		if err == nil && n == 0 {
			return 0
		}
		fmt.Println("Invalid choice.")
	}
}
func readAmount() (float64, bool) {
	fmt.Print("Amount: ")
	amount, err := strconv.ParseFloat(readLine(), 64)
	if err != nil {
		fmt.Println("PLEASE ENTER NUMBER")
		return 0, false
	}
	return amount, true
}
func MyLibrary(libe *library.Library) {
	for {
		var choice int
		choice = LibMenu()
		switch choice {
		case 1:
			var book library.Book
			fmt.Print("ID: ")
			book.ID = readLine()
			fmt.Print("Title: ")
			book.Title = readLine()
			fmt.Print("Author: ")
			book.Author = readLine()
			err := libe.AddBook(book)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("The Book has been planted")
			}
		case 2:
			var id string
			fmt.Println("Id of Book:")
			id = readLine()
			err := libe.BorrowBook(id)
			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Book borrowed")
			}

		case 3:
			fmt.Print("ID: ")
			id := readLine()
			err := libe.ReturnBook(id)
			if err != nil {
				fmt.Println("Error!", err)
			} else {
				fmt.Println("book returned.")
			}
		case 4:
			books := libe.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("no available books(")
				continue
			}
			for _, book := range books {
				fmt.Println("ID:", book.ID, "Title:", book.Title, "Author:", book.Author)
			}
		case 0:
			return
		}
	}
}
func MyBank(acc *bank.BankAccount) {
	for {
		switch BankMenu() {
		case 1:
			amount, ok := readAmount()
			if !ok {
				continue
			}
			if err := acc.Deposit(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("Deposited %.2f.\n", amount)
			}
		case 2:
			amount, ok := readAmount()
			if !ok {
				continue
			}
			if err := acc.Withdraw(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("Withdrew %.2f.\n", amount)
			}
		case 3:
			fmt.Printf("Balance: %.2f\n", acc.GetBalance())
		case 4:
			if len(acc.Transactions) == 0 {
				fmt.Println("No transactions yet.")
				continue
			}
			for i, t := range acc.Transactions {
				fmt.Printf("%d. %s %.2f\n", i+1, t.Type, t.Amount)
			}
		case 0:
			return
		}
	}
}
func main() {
	libe := library.NewLibrary()
	acc := bank.NewestBankAccount("1001", "Beymzhan Otegen")
	for {
		var choice int
		choice = Menu()
		switch choice {
		case 1:
			MyLibrary(libe)
		case 2:
			shapes.PrintShapes()
		case 3:
			company.MyCompany()
		case 4:
			MyBank(acc)
		case 0:
			return
		}
	}
}
func readLine() string {
	line, _ := reader.ReadString('\n')
	return strings.TrimSpace(line)
}
