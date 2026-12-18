package library

func LMS() {
	type Book struct {
		Id         string
		Title      string
		Author     string
		IsBorrowed bool
	}
	type Library struct {
		Books []Book
	}
}
