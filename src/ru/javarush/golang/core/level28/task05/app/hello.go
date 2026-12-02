package app

import "app/internal/message"

// Hello — публичный API: наружу отдаём только эту функцию, скрывая internal.
func Hello(name string) string {
	// TODO: Верните наружу приветствие, сформированное во внутреннем пакете (internal/message).
	return message.Text(name)
}
