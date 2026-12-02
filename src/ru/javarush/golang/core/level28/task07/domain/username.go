package domain

import "canon/internal/strutil"

// CanonicalUserName возвращает каноническое имя пользователя.
func CanonicalUserName(s string) string {
	return strutil.Normalize(s)
}
