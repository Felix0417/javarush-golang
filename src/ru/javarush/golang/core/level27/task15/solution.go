package main

/*
Вы ведёте маленький трекер задач: часть задач уже закрыта, часть ещё “горит”. Вам нужен вывод только по тем, что не
сделаны — и важно сохранить исходный порядок, потому что это порядок добавления (и так удобнее читать).

Опишите структуру Task с полями ID int, Title string, Done bool.

Напишите программу, которая читает n, затем n записей задач в формате id done title, где done — число 0 или 1, а title —
одно слово.

В коде должна быть функция Undone(tasks []Task) []Task, которая возвращает новый слайс только с невыполненными задачами
(Done == false), сохраняя исходный порядок. Программа должна вывести невыполненные задачи построчно в формате id title.
Если невыполненных задач нет, программа должна вывести NOTHING.
*/

import (
	"bufio"
	"fmt"
	"os"
)

type Task struct {
	ID    int
	Title string
	Done  bool
}

// Undone возвращает новый слайс только с невыполненными задачами, сохраняя порядок.
func Undone(tasks []Task) []Task {
	// TODO: Отберите только невыполненные задачи (Done == false), сохранив исходный порядок.
	// TODO: Функция должна возвращать новый слайс и не изменять входной tasks.
	if len(tasks) == 0 {
		return []Task{}
	}

	res := make([]Task, 0, len(tasks))
	for _, task := range tasks {
		if !task.Done {
			res = append(res, task)
		}
	}

	return res
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	var n int
	fmt.Fscan(in, &n)

	tasks := make([]Task, 0, n)
	for i := 0; i < n; i++ {
		var id int
		var doneInt int
		var title string
		fmt.Fscan(in, &id, &doneInt, &title)

		// TODO: Преобразуйте doneInt (0/1) в bool по правилу:
		// TODO: doneInt == 0 -> Done=false, doneInt == 1 -> Done=true.
		done := doneInt == 1

		tasks = append(tasks, Task{
			ID:    id,
			Title: title,
			Done:  done,
		})
	}

	undone := Undone(tasks)

	if len(undone) == 0 {
		fmt.Fprintln(out, "NOTHING")
		return
	}

	for _, t := range undone {
		fmt.Fprintln(out, t.ID, t.Title)
	}
}
