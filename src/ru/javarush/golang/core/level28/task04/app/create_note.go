package app

import (
	"context"
	"fmt"

	"example.com/noter/domain"
)

type NoteStore interface {
	NextID(context.Context) (int, error)
	Save(context.Context, domain.Note) error
}

func CreateNote(ctx context.Context, store NoteStore, title string) (domain.Note, error) {
	id, err := store.NextID(ctx)
	if err != nil {
		// TODO: Оберните ошибку через fmt.Errorf с %w, чтобы сохранялась исходная причина ошибки.
		return domain.Note{}, fmt.Errorf("next id: %w", err)
	}

	note, err := domain.NewNote(id, title)
	if err != nil {
		return domain.Note{}, err
	}

	// TODO: Сохраните заметку через store.Save и корректно обработайте/оберните ошибку.
	if err = store.Save(ctx, note); err != nil {
		return domain.Note{}, fmt.Errorf("save note: %w", err)
	}

	return note, nil
}
