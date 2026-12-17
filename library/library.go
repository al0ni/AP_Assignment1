package library

import "fmt"

type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

type Library struct {
	books map[string]Book
}

func NewLibrary() *Library {
	return &Library{
		books: make(map[string]Book),
	}
}

func (l *Library) AddBook(book Book) error {
	if book.ID == "" {
		return fmt.Errorf("book ID can't be empty")
	}
	if book.Author == "" {
		return fmt.Errorf("author cannot be empty")
	}
	if book.Title == "" {
		return fmt.Errorf("title cannot be empty")
	}

	_, exists := l.books[book.ID]
	if exists {
		return fmt.Errorf("book already exists")
	}

	l.books[book.ID] = book

	return nil
}

func (l *Library) BorrowBook(id string) error {
	_, exists := l.books[id]
	if !exists {
		return fmt.Errorf("Book not found")
	}
	book := l.books[id]
	if book.IsBorrowed {
		return fmt.Errorf("book is already borrowed")
	}
	book.IsBorrowed = true
	l.books[id] = book
	return nil
}

func (l *Library) ReturnBook(id string) error {
	_, exists := l.books[id]
	if !exists {
		return fmt.Errorf("Book not found")
	}
	book := l.books[id]
	if !book.IsBorrowed {
		return fmt.Errorf("book is not borrowed")
	}
	book.IsBorrowed = false
	l.books[id] = book
	return nil
}

func (l *Library) ListAvailableBooks() []Book {
	availableBooks := []Book{}

	for _, book := range l.books {
		if !book.IsBorrowed {
			availableBooks = append(availableBooks, book)
		}
	}

	return availableBooks
}
