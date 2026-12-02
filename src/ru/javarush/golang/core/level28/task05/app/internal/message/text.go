package message

import "fmt"

// Text — внутренняя генерация текста приветствия (пакет в internal).
func Text(name string) string {
	// TODO: Сформируйте и верните строку приветствия для указанного имени по требованиям задачи.
	return fmt.Sprintf("hello, %s", name)
}
