package main

/*
Вы делаете маленький “переносчик” данных: пользователь вводит одно слово, а вы хотите показать, как превратить строку
в io.Reader, а потом потоково скопировать её в память. Это типичный приём, когда данные нужно “прогнать” через общий I/O-интерфейс.

Программа читает из stdin одно слово (без пробелов) в переменную inputWord. Затем создаёт источник через
strings.NewReader(inputWord) и переносит данные в bytes.Buffer с помощью io.Copy.

После копирования программа должна вывести (каждое значение — с новой строки, без дополнительных слов):
- исходную строку, полученную из буфера
- число записанных байтов
- значение err
*/

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	var inputWord string
	fmt.Fscan(os.Stdin, &inputWord) // читаем ровно одно слово (токен)

	// TODO: Создайте io.Reader поверх inputWord через strings.NewReader(inputWord).
	reader := strings.NewReader(inputWord)

	var buf bytes.Buffer

	// TODO: Скопируйте данные из reader в buf через io.Copy(&buf, reader),
	// TODO: сохраните количество записанных байтов (written) и ошибку (err).

	written, err := io.Copy(&buf, reader)

	// TODO: Получите скопированную строку строго через buf.String() после копирования.
	result := buf.String()

	// TODO: Выведите ровно три значения (каждое с новой строки) без лишнего текста:
	// TODO: (1) result, (2) written, (3) err (fmt.Println(err); при успехе должно быть <nil>).
	fmt.Printf("%s\n%d\n%v\n", result, written, err)

}
