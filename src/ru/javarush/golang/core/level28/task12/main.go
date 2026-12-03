package main

/*
Вы делаете импорт данных “пачкой”: приходит список названий, и вам важно сохранить все корректные элементы, даже если в
середине списка встречаются ошибки. Это типичная история из реальных приложений: импорт не должен падать от одного битого
элемента, но ошибки всё равно нужно собрать и показать.

Сделайте приложение, которое импортирует список названий и сохраняет корректные элементы, даже если в списке встречаются
ошибки. Зависимости должны передаваться в App через Deps, без глобальных переменных.

Создайте пакет domain с типом Item (ID int, Name string) и ошибкой ErrEmptyName с текстом empty name. Функция
NewItem(id int, name string) (Item, error) должна возвращать ErrEmptyName, если name пустой.

В пакете app объявите два интерфейса: IDSource (NextID(ctx context.Context) (int, error)) и
ItemStore (Save(ctx context.Context, it domain.Item) error). Создайте Deps (IDs IDSource, Store ItemStore, Out io.Writer),
тип App и конструктор NewApp(deps Deps) (*App, error), который возвращает ошибку nil ids при nil IDs и nil store при nil Store,
а Out по умолчанию делает io.Discard.

Реализуйте метод AddMany(ctx, names []string) (added int, err error): для каждого имени пытается создать и сохранить Item;
при успехе печатает в Out строку added: <id> <name>; при ошибке не останавливается и накапливает ошибки через errors.Join.
Метод возвращает количество успешно добавленных и итоговую ошибку (nil, если ошибок не было).

В main соберите реализации: простой последовательный IDs‑генератор и in‑memory Store. Вызовите AddMany для
списка: ["alpha", "", "beta", ""] и после этого напечатайте в stdout строку done: N, а затем (если err не nil) напечатайте
import errors: и текст ошибки.
*/

import (
	"context"
	"fmt"
	"os"

	"myproject/app"
	"myproject/domain"
)

type seqIDs struct {
	next int
}

func (s *seqIDs) NextID(ctx context.Context) (int, error) {
	s.next++
	return s.next, nil
}

type memStore struct {
	items map[int]domain.Item
}

func newMemStore() *memStore {
	return &memStore{items: make(map[int]domain.Item)}
}

func (s *memStore) Save(ctx context.Context, it domain.Item) error {
	s.items[it.ID] = it
	return nil
}

func main() {
	ctx := context.Background()

	a, err := app.NewApp(app.Deps{
		IDs:   &seqIDs{},
		Store: newMemStore(),
		Out:   os.Stdout,
	})
	if err != nil {
		// В задаче поведение на ошибке конструктора не оговорено
		fmt.Fprintln(os.Stdout, err)
		return
	}

	added, importErr := a.AddMany(ctx, []string{"alpha", "", "beta", ""})

	fmt.Fprintf(os.Stdout, "done: %d\n", added)
	if importErr != nil {
		fmt.Fprintln(os.Stdout, "import errors:")
		fmt.Fprintln(os.Stdout, importErr)
	}
}
