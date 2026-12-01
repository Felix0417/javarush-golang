package app

/*
Представьте, что вы делаете консольный прототип todo‑приложения: пользователь вводит название дела, а программа добавляет
его в хранилище и печатает результат. Важно, чтобы слой app умел “ставить задачу в очередь”, но не знал, где именно она
хранится (в памяти, в файле или в базе). Поэтому хранилище будет зависимостью, передаваемой через интерфейс.

Считайте, что module path проекта: "example.com/todoapp".

Создайте пакет domain с сущностью Todo: ID (int), Title (string), Done (bool) и конструктором
NewTodo(id int, title string) (Todo, error), который возвращает ошибку при пустом title.

Создайте пакет app с файлом app/add_todo.go. В нём объявите интерфейс TodoStore с методами
NextID(ctx context.Context) (int, error) и Save(ctx context.Context, t domain.Todo) error. Реализуйте
функцию AddTodo(ctx context.Context, store TodoStore, title string) (domain.Todo, error), которая получает новый ID,
создаёт доменную сущность и сохраняет её.

В main.go создайте простейшую реализацию хранилища прямо в main (структура + методы), вызовите app.AddTodo и
выведите: added: #<id> <title>. Если ошибка — error: <ошибка>.
*/

import (
	"context"
	"fmt"

	"example.com/todoapp/domain"
)

// TodoStore — зависимость use-case'а: app знает ЧТО сделать, но не знает ГДЕ хранится.
type TodoStore interface {
	NextID(ctx context.Context) (int, error)
	Save(ctx context.Context, t domain.Todo) error
}

// AddTodo: получить новый ID → создать доменную сущность → сохранить в хранилище.
func AddTodo(ctx context.Context, store TodoStore, title string) (domain.Todo, error) {
	id, err := store.NextID(ctx)
	if err != nil {
		// TODO: Оберните ошибку получения ID через fmt.Errorf с %w и понятным контекстом операции.
		return domain.Todo{}, fmt.Errorf("error nextId: %w", err)
	}

	t, err := domain.NewTodo(id, title)
	if err != nil {
		return domain.Todo{}, err
	}

	// TODO: Сохраните t через store.Save(ctx, t); при ошибке сделайте ранний возврат и оберните её через fmt.Errorf с %w и контекстом операции.
	if err = store.Save(ctx, t); err != nil {
		return domain.Todo{}, fmt.Errorf("error saving: %w", err)
	}

	return t, nil
}
