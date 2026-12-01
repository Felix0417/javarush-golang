package console

import (
	"context"
	"fmt"
	"io"

	"example.com/noter/app"
)

func Run(ctx context.Context, in io.Reader, out io.Writer, store app.NoteStore) error {
	// Читаем ровно одно слово: заголовок заметки.
	var title string
	if _, err := fmt.Fscan(in, &title); err != nil {
		// TODO: При любой ошибке печатайте "error: <ошибка>\n" и возвращайте ошибку.
		fmt.Fprintf(out, "error: %v\n", err)
		return nil
	}

	note, err := app.CreateNote(ctx, store, title)
	if err != nil {
		// TODO: При любой ошибке печатайте "error: <ошибка>\n" и возвращайте ошибку.
		fmt.Fprintf(out, "error: %v\n", err)
		return nil
	}

	// TODO: Выведите подтверждение в формате "created: #<id> <title>\n".
	fmt.Fprintf(out, "created\n")
	_ = note // оставляем переменную, чтобы её можно было использовать при доработке вывода
	return nil
}
