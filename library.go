package library

import (
	"errors"
	"fmt"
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
	return &Library{books: make(map[string]Book)}
}

func (l *Library) AddBook(b Book) error {
	if b.ID == "" {
		return errors.New("book ID must not be empty")
	}
	if _, ok := l.books[b.ID]; ok {
		return fmt.Errorf("book with ID %s already exists", b.ID)
	}
	l.books[b.ID] = b
	return nil
}
