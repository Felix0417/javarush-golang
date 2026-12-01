package main

/*
Вы собираете “карманную библиотеку” для учёта книг: регистрируете книги в памяти и умеете выводить список. Архитектурное
правило такое: слой app описывает сценарии и интерфейс хранилища, а конкретная реализация живёт в adapters/memstore и не
тянет app импортом, чтобы не закольцеваться.

Считайте, что module path проекта: example.com/library.

Создайте пакет domain с сущностью Book: ID (int), Title (string). Добавьте конструктор
NewBook(id int, title string) (Book, error), который возвращает ошибку при пустом title.

Создайте пакет app с интерфейсом BookStore: NextID(context.Context) (int, error), Save(context.Context, domain.Book) error,
All(context.Context) ([]domain.Book, error). Реализуйте сценарий RegisterBook(ctx, store, title) (domain.Book, error),
который создаёт и сохраняет книгу, и сценарий ListBooks(ctx, store) ([]domain.Book, error), который возвращает все книги.

Создайте пакет adapters/memstore со структурой Store (в памяти), которая хранит книги и следующий ID. Реализуйте все методы,
нужные интерфейсу app.BookStore. В main.go зарегистрируйте 2 книги (например, Go, HTTP), затем получите список и выведите строки:
#<id> <title>

по одной книге на строку, отсортировав по ID по возрастанию.
*/

import (
	"context"
	"fmt"
	"sort"

	"example.com/library/adapters/memstore"
	"example.com/library/app"
)

func main() {
	ctx := context.Background()
	store := memstore.New()

	if _, err := app.RegisterBook(ctx, store, "Go"); err != nil {
		panic(err)
	}
	if _, err := app.RegisterBook(ctx, store, "HTTP"); err != nil {
		panic(err)
	}

	books, err := app.ListBooks(ctx, store)
	if err != nil {
		panic(err)
	}

	// Сортируем перед выводом для стабильного результата.
	sort.Slice(books, func(i, j int) bool { return books[i].ID < books[j].ID })

	for _, b := range books {
		fmt.Printf("#%d %s\n", b.ID, b.Title)
	}
}
