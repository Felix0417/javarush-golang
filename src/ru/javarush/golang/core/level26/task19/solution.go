package main

/*
Вы пишете “читалку” данных, которую можно остановить по сигналу: например, пользователь закрыл экран, запрос больше не
нужен, и чтение надо прекратить немедленно. В Go это обычно делается так: в процессе чтения вы регулярно проверяете
ctx.Err() и, если контекст отменён, возвращаете ошибку отмены, не продолжая работу.

Реализуйте функцию ReadNonEmptyLines(ctx context.Context, r io.Reader) ([]string, error). Она должна читать все данные
из r кусочками в буфер через цикл Read, собрать общий текст, разделить по символу "\n" и вернуть только непустые строки
(пустые строки пропускаются).

Во время чтения регулярно проверяйте ctx.Err(): если он не nil, функция должна немедленно вернуть nil и эту ошибку.

В main() сделайте два запуска: первый — чтение из bytes.NewBufferString("alpha\nbeta\n\ngamma\n") с context.Background();
второй — чтение из такого же источника, но с контекстом, который отменён заранее через WithCancel + cancel().

Формат вывода (4 строки):
- ok lines: [alpha beta gamma]
- ok err: <nil>
- cancel lines: []
- cancel err: context canceled
*/

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"
)

func ReadNonEmptyLines(ctx context.Context, r io.Reader) ([]string, error) {
	// TODO: Реализовать регулярную проверку ctx.Err() внутри цикла чтения и немедленно возвращать (nil, ctx.Err()).

	buf := make([]byte, 8)
	var all bytes.Buffer

	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		n, err := r.Read(buf)
		if n > 0 {
			all.Write(buf[:n])
		}

		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
	}

	parts := strings.Split(all.String(), "\n")

	// TODO: Вернуть только непустые строки (пустые пропускать), как требует условие.
	lines := make([]string, 0, len(parts))
	for _, part := range parts {
		if part != "" {
			lines = append(lines, part)
		}
	}
	return lines, nil
}

func main() {
	src := "alpha\nbeta\n\ngamma\n"

	okLines, okErr := ReadNonEmptyLines(context.Background(), bytes.NewBufferString(src))
	fmt.Printf("ok lines: %v\n", okLines)
	fmt.Printf("ok err: %v\n", okErr)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // отменяем заранее, до вызова

	cancelLines, cancelErr := ReadNonEmptyLines(ctx, bytes.NewBufferString(src))
	fmt.Printf("cancel lines: %v\n", cancelLines)
	fmt.Printf("cancel err: %v\n", cancelErr)
}
