package app

import (
	"canon/app/internal/validate"
	"canon/domain"
)

// PrepareUserName возвращает каноническое имя из domain и ошибку из validate.
func PrepareUserName(s string) (string, error) {
	canonical := domain.CanonicalUserName(s)
	err := validate.UserName(canonical)
	return canonical, err
}
