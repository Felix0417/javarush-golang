package domain

import "errors"

// Note — доменная модель. Тут же держим инварианты (валидацию).
type Note struct {
	ID   int
	Text string
}

var ErrEmptyText = errors.New("empty text")

func NewNote(id int, text string) (Note, error) {
	// TODO: Добавьте валидацию: при пустом text возвращайте ErrEmptyText.
	if text == "" {
		return Note{}, ErrEmptyText
	}

	return Note{ID: id, Text: text}, nil
}
