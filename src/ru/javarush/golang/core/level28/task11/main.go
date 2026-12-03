package main

/*
Вам поручили сделать “сервис заметок”, но с правильной архитектурной привычкой: домен отвечает за валидацию, app — за
сценарии, адаптер — за хранение, а main — за сборку. Это похоже на конструктор: детали можно менять местами, но
стыки (интерфейсы) должны совпадать.

Соберите маленькое приложение из трёх пакетов: domain, app, adapters/memstore.

В пакете domain создайте тип Note с полями ID int и Text string, а также ошибку ErrEmptyText с текстом empty text.
Напишите функцию NewNote(id int, text string) (Note, error), которая возвращает ErrEmptyText при пустом тексте.

В пакете app объявите интерфейс NoteStore с методами NextID(ctx context.Context) (int, error) и
Save(ctx context.Context, n domain.Note) error. Создайте Deps (Store NoteStore, Out io.Writer), тип App и конструктор
NewApp(deps Deps) (*App, error): Store обязателен (ошибка nil store), Out по умолчанию io.Discard. Реализуйте метод
AddAndSave(ctx, text string) (domain.Note, error), который берёт ID, создаёт заметку и сохраняет её.

В adapters/memstore сделайте in‑memory реализацию (map[int]domain.Note).

В main создайте memstore, соберите App, вызовите AddAndSave для текста first note и выведите в stdout
строку: saved: <id> <text>
*/

import (
	"context"
	"fmt"
	"os"

	"solution/adapters/memstore"
	"solution/app"
)

func main() {
	store := memstore.New()

	a, _ := app.NewApp(app.Deps{
		Store: store,
		Out:   os.Stdout,
	})

	n, _ := a.AddAndSave(context.Background(), "first note")
	fmt.Printf("saved: %d %s", n.ID, n.Text)
}
