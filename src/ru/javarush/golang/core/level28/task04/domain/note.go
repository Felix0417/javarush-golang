package domain

import (
	"errors"
	"strings"
)

var EmptyTitleError = errors.New("empty title")

type Note struct {
	ID    int
	Title string
}

func NewNote(id int, title string) (Note, error) {
	// TODO: Добавьте валидацию: пустой title должен приводить к ошибке.
	if strings.TrimSpace(title) == "" {
		return Note{}, EmptyTitleError
	}

	return Note{
		ID:    id,
		Title: title,
	}, nil
}
