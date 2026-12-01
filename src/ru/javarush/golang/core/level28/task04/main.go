package main

/*
Вы делаете мини‑приложение “Заметки”: пользователь вводит короткий заголовок, приложение создаёт заметку и печатает
подтверждение. Команда хочет, чтобы весь ввод/вывод был вынесен в отдельный CLI‑адаптер, а домен и сценарии приложения
оставались тестируемыми и “немыми”.

Считайте, что module path проекта: "example.com/noter".

Создайте пакет domain с сущностью Note: ID (int), Title (string). Конструктор NewNote(id int, title string) (Note, error)
возвращает ошибку, если title пустая строка.

Создайте пакет app с интерфейсом NoteStore: NextID(context.Context) (int, error) и Save(context.Context, domain.Note) error.
Реализуйте сценарий CreateNote(ctx, store, title) (domain.Note, error).

Создайте пакет adapters/console с функцией Run(ctx context.Context, in io.Reader, out io.Writer, store app.NoteStore) error.
Эта функция должна прочитать из in одно слово title, вызвать app.CreateNote, а затем либо написать в out строку "created: #<id> <title>\n", либо при ошибке написать "error: <ошибка>\n" и вернуть ошибку.

В main.go создайте memstore‑реализацию NoteStore (можно прямо в main), затем вызовите
console.Run(context.Background(), os.Stdin, os.Stdout, store).
*/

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
