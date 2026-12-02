package main

/*
У вас в проекте появляется правило: имена пользователей нужно хранить в “каноническом” виде — в нижнем регистре. Причём
нормализация строки — общая утилита, доступная нескольким слоям, а вот валидация “не пусто” — внутренняя кухня слоя app.
Вы хотите, чтобы это разделение было закреплено структурой пакетов.

Соберите проект со структурой пакетов: cmd/demo, domain, app, internal/strutil и app/internal/validate.

Пакет internal/strutil должен содержать функцию Normalize(s string) string, которая приводит строку к нижнему регистру.
Пакет domain должен содержать функцию CanonicalUserName(s string) string, которая вызывает strutil.Normalize и возвращает
результат.

Пакет app/internal/validate должен содержать функцию UserName(s string) error, которая запрещает пустое имя после
нормализации. Пакет app должен содержать функцию PrepareUserName(s string) (string, error): она возвращает canonical‑имя
из domain и ошибку из validate.

Пакет cmd/demo читает имя, вызывает app.PrepareUserName и печатает либо USER: <name>, либо ERROR: <msg>.
*/

import (
	"canon/app"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	b, _ := io.ReadAll(os.Stdin)

	// Снимаем только перевод строки, пробелы оставляем как есть.
	in := strings.TrimRight(string(b), "\r\n")

	name, err := app.PrepareUserName(in)
	if err != nil {
		fmt.Printf("ERROR: %s\n", err)
		return
	}

	fmt.Printf("USER: %s\n", name)
}
