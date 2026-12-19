package library

import "fmt"

type Book struct {
	Id         string
	Title      string
	Author     string
	IsBorrowed bool
}
type Library struct {
	Books map[string]Book
}

func NewLibrary() *Library {
	return &Library{
		Books: make(map[string]Book),
	}
}
func (libe *Library) AddBook(book Book) {
	libe.Books[book.Id] = book
}
func (libe *Library) BorrowBook(id string) (Book, bool) {
	book, ok := libe.Books[id]
	if !ok {
		return Book{}, false
	}
	if book.IsBorrowed {
		return book, false
	}
	book.IsBorrowed = true
	libe.Books[id] = book
	return book, true
}
func (libe *Library) ListBooks() {
	if len(libe.Books) == 0 {
		fmt.Println("Nothing here.")
		return
	}
	for _, book := range libe.Books {
		fmt.Println("Id:", book.Id, ", Title:", book.Title, ", Author:", book.Author, ", IsBorrowed:", book.IsBorrowed)
	}
}
