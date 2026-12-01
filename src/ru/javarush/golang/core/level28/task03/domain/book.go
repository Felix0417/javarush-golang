package domain

import (
	"errors"
	"strings"
)

var EmptyTitleError = errors.New("empty title")

// Book — доменная сущность: только данные и инварианты.
type Book struct {
	ID    int
	Title string
}

// NewBook — конструктор с проверкой инварианта (пустой title запрещён).
func NewBook(id int, title string) (Book, error) {
	// TODO: Добавьте валидацию: при пустом title возвращайте ошибку.
	// TODO: Конструктор не должен делать I/O и не должен зависеть от app/adapters.
	if strings.TrimSpace(title) == "" {
		return Book{}, EmptyTitleError
	}

	return Book{ID: id, Title: title}, nil
}
