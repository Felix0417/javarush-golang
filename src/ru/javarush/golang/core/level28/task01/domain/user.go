package domain

import "errors"

// Доменная модель: никаких fmt/Scan/Print и вообще никакого I/O.

type User struct {
	ID   int
	Name string
	Age  int
}

var (
	ErrEmptyName   = errors.New("empty name")
	ErrNegativeAge = errors.New("negative age")
)

func NewUser(id int, name string, age int) (User, error) {
	if name == "" {
		return User{}, ErrEmptyName
	}

	// TODO: Добавьте валидацию возраста и возвращайте доменную ошибку ErrNegativeAge.
	// TODO: Проверьте, что при любой ошибке возвращается (User{}, error).
	if age < 0 {
		return User{}, ErrNegativeAge
	}

	return User{
		ID:   id,
		Name: name,
		Age:  age,
	}, nil
}
