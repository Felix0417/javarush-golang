package domain

import (
	"errors"
	"strings"
)

// Todo — доменная сущность "дело".
type Todo struct {
	ID    int
	Title string
	Done  bool
}

// NewTodo создаёт Todo и проверяет инвариант: title не должен быть пустым.
// Важно: никакого I/O, только бизнес-валидация.
func NewTodo(id int, title string) (Todo, error) {
	// TODO: Реализуйте валидацию title: пустая строка (в т.ч. состоящая только из пробелов) должна приводить к ошибке.
	// TODO: При ошибке возвращайте (Todo{}, error) и не делайте никакого I/O (ничего не печатайте и не читайте).
	if strings.TrimSpace(title) == "" {
		return Todo{}, errors.New("title is required")
	}

	return Todo{
		ID:    id,
		Title: title,
		Done:  false,
	}, nil
}
