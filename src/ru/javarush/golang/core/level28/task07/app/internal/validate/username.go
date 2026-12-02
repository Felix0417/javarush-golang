package validate

import (
	"errors"
)

// UserName запрещает пустое имя после нормализации (нижний регистр).
// Важно: этот пакет не импортирует internal/strutil по требованию.
func UserName(s string) error {
	// TODO: Запретите пустое имя после нормализации (нижний регистр). Учитывайте результат нормализации.
	if s == "" {
		return errors.New("user name is empty")
	}
	return nil
}
