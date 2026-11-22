package main

/*
Вы делаете более “строгий” режим превью: не “не больше N”, а “ровно N байт”. Это удобно, например, когда протокол требует
считать строго определённое число байтов. Здесь важно увидеть поведение, когда данных не хватает: часть может скопироваться,
а операция завершится ошибкой (обычно EOF).

Программа читает из stdin слово sourceText (без пробелов) и целое число bytesToCopy (N ≥ 0). Затем пытается скопировать
ровно bytesToCopy байтов из strings.NewReader(sourceText) в bytes.Buffer, используя io.CopyN.

После попытки копирования выведите:
- то, что успело скопироваться в буфер
- количество скопированных байтов written
- значение err

Если данных в sourceText меньше, чем bytesToCopy, копирование должно завершиться с ошибкой, но written и содержимое буфера
должны отражать частичный прогресс.
*/

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	in := bufio.NewReader(os.Stdin)

	var sourceText string
	var bytesToCopy int
	fmt.Fscan(in, &sourceText, &bytesToCopy)

	src := strings.NewReader(sourceText) // источник строго задан
	var buf bytes.Buffer                 // приёмник строго задан

	var written int64
	var err error

	// TODO: Реализуйте попытку копирования РОВНО bytesToCopy байт из src в &buf через io.CopyN.
	// TODO: Сохраните оба результата (written и err), без дополнительной обработки, скрывающей частичный прогресс.
	// TODO: Обратите внимание, что bytesToCopy (int) нужно корректно привести к типу, который ожидает io.CopyN.
	written, err = io.CopyN(&buf, src, int64(bytesToCopy))

	// Вывод строго 3 строки, без доп. обработки ошибок.
	fmt.Println(buf.String())
	fmt.Println(written)
	fmt.Println(err)
}
