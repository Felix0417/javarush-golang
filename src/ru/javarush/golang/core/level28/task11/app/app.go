package app

import (
	"context"
	"errors"
	"io"

	"solution/domain"
)

// NoteStore — контракт хранения, объявляется там, где используется (в app).
type NoteStore interface {
	NextID(ctx context.Context) (int, error)
	Save(ctx context.Context, n domain.Note) error
}

type Deps struct {
	Store NoteStore
	Out   io.Writer
}

type App struct {
	store NoteStore
	out   io.Writer
}

func NewApp(deps Deps) (*App, error) {
	if deps.Store == nil {
		return nil, errors.New("nil store")
	}
	if deps.Out == nil {
		deps.Out = io.Discard // дефолт без шума в логике use-case
	}

	return &App{
		store: deps.Store,
		out:   deps.Out,
	}, nil
}

// AddAndSave — сценарий: получить ID → создать доменную сущность → сохранить.
func (a *App) AddAndSave(ctx context.Context, text string) (domain.Note, error) {
	id, err := a.store.NextID(ctx)
	if err != nil {
		return domain.Note{}, err
	}

	// TODO: Реализуйте сценарий добавления и сохранения заметки: создайте note через domain.NewNote и сохраните через Store.Save.
	store, err := domain.NewNote(id, text)
	if err != nil {
		return domain.Note{}, err
	}

	if err = a.store.Save(ctx, store); err != nil {
		return domain.Note{}, err
	}

	return store, nil
}
