package app

import "titlecheck/app/internal/validate"

// ValidateTitle — публичный API app: CLI не должен знать про internal-валидатор.
func ValidateTitle(s string) error {
	return validate.Title(s)
}
