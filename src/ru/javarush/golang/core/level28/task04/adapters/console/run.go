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
		return fmt.Errorf("read title %w", err)
	}

	note, err := app.CreateNote(ctx, store, title)
	if err != nil {
		// TODO: При любой ошибке печатайте "error: <ошибка>\n" и возвращайте ошибку.
		fmt.Fprintf(out, "error: %v\n", err)
		return fmt.Errorf("create note %w", err)
	}

	// TODO: Выведите подтверждение в формате "created: #<id> <title>\n".
	fmt.Fprintf(out, "created: #%d %s\n", note.ID, title)
	return nil
}
