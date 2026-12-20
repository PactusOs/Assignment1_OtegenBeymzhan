package library

import "fmt"

type Book struct {
	ID         string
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
func (libe *Library) AddBook(book Book) error {
	if _, exists := libe.Books[book.ID]; exists {
		return fmt.Errorf("book with id %s already exists", book.ID)
	}
	libe.Books[book.ID] = book
	return nil
}
func (libe *Library) BorrowBook(id string) error {
	book, ok := libe.Books[id]
	if !ok {
		return fmt.Errorf("no books %s found", id)
	}
	if book.IsBorrowed {
		return fmt.Errorf("the book %s already taken", id)
	}
	book.IsBorrowed = true
	libe.Books[id] = book
	return nil
}
func (libe *Library) ListAvailableBooks() []Book {
	var lisa []Book
	for _, book := range libe.Books {
		if !book.IsBorrowed {
			lisa = append(lisa, book)
		}
	}
	return lisa
}
func (libe *Library) ReturnBook(id string) error {
	book, ok := libe.Books[id]
	if !ok {
		return fmt.Errorf("book %s is not found", id)
	}
	if !book.IsBorrowed {
		return fmt.Errorf("book %s is not borrowed", id)
	}
	book.IsBorrowed = false
	libe.Books[id] = book
	return nil
}
