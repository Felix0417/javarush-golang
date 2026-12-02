package validate

import (
	"errors"
	"fmt"
	"unicode/utf8"
)

const MaxTitleLen = 10

// Title — строгая внутренняя проверка заголовка.
func Title(s string) error {
	// TODO: Реализуйте проверку заголовка: пустая строка и строка длиннее MaxTitleLen должны возвращать ошибку.
	// TODO: Текст ошибки должен быть коротким и в нижнем регистре.
	// TODO: Создавайте ошибки через errors.New или fmt.Errorf (без %w).
	if s == "" {
		return errors.New("title is empty")
	} else if utf8.RuneCountInString(s) > MaxTitleLen {
		return fmt.Errorf("title must contain at most %d characters", MaxTitleLen)
	}
	return nil
}
