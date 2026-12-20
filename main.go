package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/PactusOs/Assignment1_OtegenBeymzhan/library"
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
		fmt.Fscanln(reader, &input)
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

func BabylonLibrary(libe *library.Library) {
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
			fmt.Scanln(&id)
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
				fmt.Println("Book returned.")
			}
		case 4:
			books := libe.ListBooks()
			if len(books) == 0 {
				fmt.Println("No available books(")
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
			BabylonLibrary(libe)
		case 2, 3, 4:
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
