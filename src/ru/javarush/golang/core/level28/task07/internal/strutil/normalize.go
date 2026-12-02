package strutil

import "strings"

// Normalize приводит строку к "каноническому" виду (нижний регистр).
func Normalize(s string) string {
	// TODO: Реализуйте нормализацию строки: приведите к нижнему регистру через strings.ToLower.
	return strings.ToLower(s)
}
