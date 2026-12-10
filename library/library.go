package library

import (
	"fmt"
	"sort"
	"strings"
)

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

func (library *Library) AddBook(book Book) error {
	if strings.TrimSpace(book.ID) == "" {
		return fmt.Errorf("book ID must not be empty")
	}

	if strings.TrimSpace(book.Title) == "" {
		return fmt.Errorf("book title must not be empty")
	}

	if strings.TrimSpace(book.Author) == "" {
		return fmt.Errorf("book author must not be empty")
	}

	if _, exists := library.books[book.ID]; exists {
		return fmt.Errorf("book with ID %s already exists", book.ID)
	}

	library.books[book.ID] = book
	return nil
}

func (library *Library) BorrowBook(id string) error {
	book, exists := library.books[id]

	if !exists {
		return fmt.Errorf("book %s not found", id)
	}

	if book.IsBorrowed {
		return fmt.Errorf("book %s is already borrowed", id)
	}

	book.IsBorrowed = true
	library.books[id] = book

	return nil
}

func (library *Library) ReturnBook(id string) error {
	book, exists := library.books[id]

	if !exists {
		return fmt.Errorf("book %s not found", id)
	}

	if !book.IsBorrowed {
		return fmt.Errorf("book %s is not borrowed", id)
	}

	book.IsBorrowed = false
	library.books[id] = book

	return nil
}

func (library *Library) ListAvailableBooks() []Book {
	availableBooks := make([]Book, 0)

	for _, book := range library.books {
		if !book.IsBorrowed {
			availableBooks = append(availableBooks, book)
		}
	}

	sort.Slice(availableBooks, func(first, second int) bool {
		return availableBooks[first].ID < availableBooks[second].ID
	})

	return availableBooks
}
