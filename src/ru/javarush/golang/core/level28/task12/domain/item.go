package domain

import "errors"

type Item struct {
	ID   int
	Name string
}

var ErrEmptyName = errors.New("empty name")

func NewItem(id int, name string) (Item, error) {
	// TODO: Реализуйте валидацию: если name пустой — вернуть ErrEmptyName.
	// TODO: Иначе вернуть Item с заполненными полями ID и Name.
	if name == "" {
		return Item{}, ErrEmptyName
	}

	return Item{ID: id, Name: name}, nil
}
