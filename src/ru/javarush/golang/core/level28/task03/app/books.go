package app

import (
	"context"
	"fmt"

	"example.com/library/domain"
)

// BookStore — контракт хранилища, объявляем там, где используем (в app).
type BookStore interface {
	NextID(context.Context) (int, error)
	Save(context.Context, domain.Book) error
	All(context.Context) ([]domain.Book, error)
}

// RegisterBook — сценарий: получить новый ID → создать Book → сохранить.
func RegisterBook(ctx context.Context, store BookStore, title string) (domain.Book, error) {
	// TODO: Реализуйте сценарий регистрации книги:
	// TODO: 1) получить новый ID через store.NextID (ошибку обернуть через fmt.Errorf с %w)
	id, err := store.NextID(ctx)
	if err != nil {
		return domain.Book{}, fmt.Errorf("error nextId: %w", err)
	}

	// TODO: 2) создать книгу через domain.NewBook
	book, err := domain.NewBook(id, title)
	if err != nil {
		return domain.Book{}, err
	}

	// TODO: 3) сохранить книгу через store.Save (ошибку обернуть через fmt.Errorf с %w)
	if err = store.Save(ctx, book); err != nil {
		return domain.Book{}, fmt.Errorf("error save: %w", err)
	}

	// TODO: 4) вернуть созданную книгу
	return book, nil
}

// ListBooks — сценарий: просто вернуть все книги (без модификации хранилища).
func ListBooks(ctx context.Context, store BookStore) ([]domain.Book, error) {
	// TODO: Реализуйте сценарий получения списка книг через store.All.
	// TODO: Важно: не модифицируйте данные внутри хранилища (в т.ч. порядок/содержимое).

	books, err := store.All(ctx)
	if err != nil {
		return nil, fmt.Errorf("error listBooks: %w", err)
	}
	return books, nil
}
