package memstore

import (
	"context"

	"solution/domain"
)

// Store — простая in-memory реализация на map.
// ID выдаём строго возрастающим, начиная с 1.
type Store struct {
	next int
	m    map[int]domain.Note
}

func New() *Store {
	return &Store{m: make(map[int]domain.Note)}
}

func (s *Store) NextID(ctx context.Context) (int, error) {
	// TODO: Реализуйте выдачу возрастающих ID, начиная с 1 (используйте поле s.next).
	s.next++
	return s.next, nil
}

func (s *Store) Save(ctx context.Context, n domain.Note) error {
	// TODO: Реализуйте сохранение заметки в map по ключу n.ID (используйте поле s.m).
	s.m[n.ID] = n
	return nil
}
