package main

import (
	"fmt"
	"strconv"

	"github.com/PactusOs/Assignment1_OtegenBeymzhan/library"
)

func Menu() int {
	for {
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Back")
		var input string
		var n int
		fmt.Scanln(&input)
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
		fmt.Scanln(&input)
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

func main() {
	libe := library.NewLibrary()
	for {
		var choice int
		choice = Menu()
		switch choice {
		case 1:
			for {
				libChoice := LibMenu()
				switch libChoice {
				case 1:
					var book library.Book

					fmt.Println("ID:")
					fmt.Scanln(&book.Id)
					fmt.Println("Title:")
					fmt.Scanln(&book.Title)
					fmt.Println("Author:")
					fmt.Scanln(&book.Author)
					libe.AddBook(book)
					fmt.Println("The Book has been planted")

				case 2:
					var id string
					fmt.Println("Id of Book:")
					fmt.Scanln(&id)
					_, ok := libe.BorrowBook(id)
					if ok {
						fmt.Println("The Book has been borrowed")
					} else {
						fmt.Println("No book found")
					}

				case 3:
					fmt.Println("Return book")

				case 4:
					libe.ListBooks()

				case 0:
					return
				}
			}
		}
	}
}
