package main

/*
Вы пишете функцию "превью": например, для карточки товара или короткого показа лога — нужно взять не больше N байт с
начала строки. Главное условие: работа должна быть потоковой, без ручного Read-цикла и без нарезки строк по индексам —
только стандартные инструменты I/O.

Программа читает из stdin слово fullText (без пробелов) и целое число previewLimit (N ≥ 0). Создайте источник
strings.NewReader(fullText), ограничьте его через io.LimitReader, а затем перенесите данные в bytes.Buffer с помощью io.Copy.

Программа должна вывести:
- строку-превью
- количество реально скопированных байтов

Если previewLimit больше длины fullText, выведите всю строку, а количество байтов должно быть равно длине строки.
*/

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	var fullText string
	var previewLimit int64
	fmt.Fscan(os.Stdin, &fullText, &previewLimit)

	src := strings.NewReader(fullText)

	// TODO: Ограничьте чтение на previewLimit байт через io.LimitReader.
	limited := io.LimitReader(src, previewLimit)

	var buf bytes.Buffer

	// TODO: Скопируйте данные в bytes.Buffer через io.Copy (назначение должно быть &buf),
	// TODO: а во второй строке выведите written (int64), возвращённый io.Copy.
	written, _ := io.Copy(&buf, limited)

	fmt.Println(buf.String())
	fmt.Println(written)
}
