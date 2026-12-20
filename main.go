package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/PactusOs/Assignment1_OtegenBeymzhan/company"
	"github.com/PactusOs/Assignment1_OtegenBeymzhan/library"
	"github.com/PactusOs/Assignment1_OtegenBeymzhan/shapes"
)

var reader = bufio.NewReader(os.Stdin)

func Menu() int {
	for {
		fmt.Println("1. Library")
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
		fmt.Println("1. Add Book")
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
			readLine()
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
func main() {
	libe := library.NewLibrary()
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
			fmt.Println(" ")
		case 0:
			return
		}
	}
}
func readLine() string {
	line, _ := reader.ReadString('\n')
	return strings.TrimSpace(line)
}
