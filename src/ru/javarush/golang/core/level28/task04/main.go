package main

import (
	"context"
	"os"
	"sync"

	"example.com/noter/adapters/console"
	"example.com/noter/domain"
)

type memStore struct {
	mu    sync.Mutex
	next  int
	notes map[int]domain.Note
}

func newMemStore() *memStore {
	return &memStore{
		next:  1,
		notes: make(map[int]domain.Note),
	}
}

func (s *memStore) NextID(context.Context) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	id := s.next
	s.next++
	return id, nil
}

func (s *memStore) Save(_ context.Context, n domain.Note) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.notes[n.ID] = n
	return nil
}

func main() {
	store := newMemStore()
	_ = console.Run(context.Background(), os.Stdin, os.Stdout, store)
}
