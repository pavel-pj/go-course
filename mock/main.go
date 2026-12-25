package main

import (
	"errors"
	"fmt"
	"log"
)

// Book и Member — из шага 1.
type Book struct {
	Title     string
	Author    string
	Year      int
	ISBN      string
	Available bool
}

type Member struct {
	Name  string
	Email string
	Books []Book
}

// NewBook создаёт доступную для выдачи книгу.
// Название и автор не пустые, год > 0.
func NewBook(title, author string, year int, isbn string) (*Book, error) {
	// TODO: валидация и создание книги

	if len(title) == 0 {
		return nil, errors.New("error: title should not be empty")
	} else if len(author) == 0 {
		return nil, errors.New("error: author should not be empty")
	} else if year == 0 {
		return nil, errors.New("error: year should not be less 0 ")

	}

	return &Book{
		Title:     title,
		Author:    author,
		Year:      year,
		ISBN:      isbn,
		Available: true,
	}, nil
}

// NewMember создаёт читателя с пустым списком книг.
// Имя и email не пустые.
func NewMember(name, email string) (*Member, error) {
	if len(name) == 0 {
		return &Member{}, errors.New("error: name should not be empty")
	} else if len(email) == 0 {
		return &Member{}, errors.New("error: email should not be empty")
	}
	return &Member{
		Name:  name,
		Email: email,
	}, nil
}

func main() {
	b, err := NewBook("Без года", "Автор", 0, "")
	if err == nil {
		log.Fatal("год 0 должен давать ошибку")
	}
	fmt.Println(b)
	if b != nil {
		log.Fatalf("при ошибке книга должна быть nil, got %+v", b)
	}
}
