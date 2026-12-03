package app

import (
	"context"
	"errors"
	"fmt"
	"io"

	"myproject/domain"
)

type IDSource interface {
	NextID(ctx context.Context) (int, error)
}

type ItemStore interface {
	Save(ctx context.Context, it domain.Item) error
}

type Deps struct {
	IDs   IDSource
	Store ItemStore
	Out   io.Writer
}

type App struct {
	ids   IDSource
	store ItemStore
	out   io.Writer
}

func NewApp(deps Deps) (*App, error) {
	if deps.IDs == nil {
		return nil, errors.New("nil ids")
	}
	if deps.Store == nil {
		return nil, errors.New("nil store")
	}
	if deps.Out == nil {
		deps.Out = io.Discard
	}

	return &App{
		ids:   deps.IDs,
		store: deps.Store,
		out:   deps.Out,
	}, nil
}

func (a *App) AddMany(ctx context.Context, names []string) (added int, err error) {
	// TODO: Реализуйте импорт списка names:
	// TODO: 1) для каждого имени получить id через a.ids.NextID(ctx)
	// TODO: 2) создать доменный объект через domain.NewItem(id, name)
	// TODO: 3) сохранить через a.store.Save(ctx, it)
	// TODO: 4) при успехе печатать в a.out строку: "added: <id> <name>" (каждый элемент с новой строки)
	// TODO: 5) при ошибках не останавливаться и накапливать их через errors.Join
	// TODO: Верните количество успешно добавленных и итоговую ошибку (nil, если ошибок не было).
	var count int
	var addErr error
	for _, name := range names {

		id, err := a.ids.NextID(ctx)
		if err != nil {
			addErr = errors.Join(addErr, err)
			continue
		}

		item, err := domain.NewItem(id, name)
		if err != nil {
			addErr = errors.Join(addErr, err)
			continue
		}

		err = a.store.Save(ctx, item)
		if err != nil {
			addErr = errors.Join(addErr, err)
			continue
		}
		fmt.Fprintln(a.out, "added:", id, name)
		count++
	}

	return count, addErr
}
