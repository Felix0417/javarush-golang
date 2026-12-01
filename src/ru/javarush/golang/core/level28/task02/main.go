package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"example.com/todoapp/app"
	"example.com/todoapp/domain"
)

// Простейшее in-memory хранилище прямо в main (адаптер).
type memoryTodoStore struct {
	nextID int
	todos  []domain.Todo
}

func (s *memoryTodoStore) NextID(ctx context.Context) (int, error) {
	id := s.nextID
	s.nextID++
	return id, nil
}

func (s *memoryTodoStore) Save(ctx context.Context, t domain.Todo) error {
	s.todos = append(s.todos, t)
	return nil
}

func main() {
	// Читаем весь stdin как title (поддерживает пробелы).
	data, _ := io.ReadAll(os.Stdin)
	title := strings.TrimSpace(string(data))

	store := &memoryTodoStore{nextID: 1}

	t, err := app.AddTodo(context.Background(), store, title)
	if err != nil {
		fmt.Printf("error: %v\n", err)
		return
	}

	fmt.Printf("added: #%d %s\n", t.ID, t.Title)
}
