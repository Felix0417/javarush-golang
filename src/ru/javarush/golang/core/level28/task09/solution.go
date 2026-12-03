package main

/*
Вы пишете "голосовой модуль" для маленького робота. По задумке робот должен уметь говорить "hello, <name>", но инженеры
не хотят, чтобы логика приветствия была намертво привязана к консоли. Сегодня робот говорит в терминал, завтра — пишет в
лог, послезавтра — в сеть. Поэтому вывод нужно внедрять через io.Writer.

Напишите программу, которая печатает приветствие, но не использует fmt.Println напрямую внутри логики приветствия.

Создайте тип Greeter, который хранит поле out типа io.Writer. Добавьте конструктор NewGreeter(out io.Writer) *Greeter:
если out равен nil, конструктор должен использовать io.Discard как безопасный вывод по умолчанию. Добавьте
метод Hello(name string), который пишет в out строку вида: "hello, <name>" (с переводом строки).

В функции main создайте Greeter, передав os.Stdout, и вызовите Hello для имени "gopher". Программа должна выводить ровно
одну строку: "hello, gopher".
*/

import (
	"fmt"
	"io"
	"os"
)

type Greeter struct {
	out io.Writer
}

func NewGreeter(out io.Writer) *Greeter {
	// TODO: Реализуйте безопасный вывод по умолчанию: если out == nil, используйте io.Discard.
	if out == nil {
		out = io.Discard
	}
	return &Greeter{out: out}
}

func (g *Greeter) Hello(name string) {
	// TODO: Сформируйте приветствие в требуемом формате (см. условие) и запишите его в g.out с переводом строки.

	if g == nil || g.out == nil {
		return
	}

	fmt.Fprintln(g.out, "hello,", name)
}

func main() {
	greeter := NewGreeter(os.Stdout)
	greeter.Hello("gopher")
}
