package memstore

import (
	"context"

	"example.com/library/domain"
)

// Store — in-memory реализация хранилища.
// Важно: не импортируем app, чтобы не получить циклические зависимости.
type Store struct {
	nextID int
	books  map[int]domain.Book
}

// New создаёт готовое к работе хранилище.
func New() *Store {
	return &Store{
		nextID: 1,
		books:  make(map[int]domain.Book),
	}
}

func (s *Store) NextID(context.Context) (int, error) {
	id := s.nextID
	s.nextID++
	return id, nil
}

func (s *Store) Save(_ context.Context, b domain.Book) error {
	s.books[b.ID] = b
	return nil
}

func (s *Store) All(context.Context) ([]domain.Book, error) {
	// Возвращаем новый слайс, чтобы внешний код не мог трогать внутреннее состояние.
	out := make([]domain.Book, 0, len(s.books))
	for _, b := range s.books {
		out = append(out, b)
	}
	return out, nil
}
