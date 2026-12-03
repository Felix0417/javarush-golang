package main

/*
Вы делаете мини‑приложение, которое печатает “следующий номер пропуска”. Номер берётся из генератора, но приложение не
должно знать, как именно он устроен: сегодня это счётчик, завтра — UUID‑сервис (пока без него). Значит, генератор — это
интерфейс, а конкретная реализация собирается в main.

Реализуйте мини‑приложение App, которое умеет печатать следующий ID, не зная, как именно этот ID генерируется.

Опишите интерфейс IDGenerator с методом Next() int. Создайте структуру App с полями gen IDGenerator и out io.Writer.
Напишите конструктор NewApp(gen IDGenerator, out io.Writer) (*App, error): если gen равен nil, нужно вернуть
ошибку "nil generator"; если out равен nil, нужно использовать io.Discard.

Добавьте метод PrintNextID(), который печатает в out строку вида: id: N где N — значение gen.Next().

В main создайте генератор Counter (структура с внутренним счётчиком), соберите App и вызовите PrintNextID три раза.
Программа должна вывести:
id: 1
id: 2
id: 3
*/

import (
	"errors"
	"fmt"
	"io"
	"os"
)

// IDGenerator объявляем со стороны потребителя (App), чтобы не зависеть от реализаций.
type IDGenerator interface {
	Next() int
}

type App struct {
	gen IDGenerator
	out io.Writer
}

func NewApp(gen IDGenerator, out io.Writer) (*App, error) {
	// TODO: Реализуйте проверку gen на nil и верните ошибку с нужным текстом (без panic).
	if gen == nil {
		return nil, errors.New("nil generator")
	}

	// TODO: Если out == nil, подставьте io.Discard.
	if out == nil {
		out = io.Discard
	}

	return &App{
		gen: gen,
		out: out,
	}, nil
}

func (a *App) PrintNextID() {
	// TODO: Получите значение через a.gen.Next() и напечатайте строго в a.out строку нужного формата с переводом строки.
	fmt.Fprintln(a.out, "id:", a.gen.Next())
}

// Counter — простая реализация генератора: 1, 2, 3, ...
type Counter struct {
	n int
}

func (c *Counter) Next() int {
	// TODO: Реализуйте генерацию следующего значения, чтобы последовательность начиналась с 1 и увеличивалась на 1 при каждом вызове.
	c.n++
	return c.n
}

func main() {
	gen := &Counter{}

	app, err := NewApp(gen, os.Stdout)
	if err != nil {
		// В этой задаче сюда не попадём, но конструктор обязан быть безопасным.
		fmt.Fprintln(os.Stderr, err)
		return
	}

	app.PrintNextID()
	app.PrintNextID()
	app.PrintNextID()
}
