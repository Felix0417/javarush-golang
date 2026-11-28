package main

/*
В саппорт-системе у вас есть список тикетов в том порядке, в котором их получили. Но для показа в отдельной панели нужен
сортированный список: сначала обычные, потом срочные, а внутри — по названию и ID. При этом исходный порядок нельзя
ломать: это “история поступления”, и она должна остаться как была. Значит, сортируем копию.

Описать тип Ticket с полями: ID (int), Urgent (bool), Title (string).

Напишите функцию SortedTickets(tickets []Ticket) []Ticket, которая возвращает новый слайс, отсортированный по правилам:
- Urgent: сначала не срочные (false), затем срочные (true),
- затем по Title по возрастанию,
- затем по ID по возрастанию.

Исходный слайс tickets после вызова SortedTickets должен оставаться в исходном порядке. Для этого функция должна делать
копию через slices.Clone и сортировать копию через slices.SortFunc с использованием cmp.Compare.

Учтите: bool не входит в cmp.Ordered, поэтому cmp.Compare(a.Urgent, b.Urgent) не скомпилируется. Приведите Urgent к
числу (false → 0, true → 1, например маленькой функцией или через map[bool]int) и сравнивайте эти числа через cmp.Compare.
*/

import (
	"cmp"
	"slices"
)

type Ticket struct {
	ID     int
	Urgent bool
	Title  string
}

func SortedTickets(tickets []Ticket) []Ticket {
	// Нельзя ломать исходный порядок: работаем только с копией.
	out := slices.Clone(tickets)

	slices.SortFunc(out, func(a, b Ticket) int {
		// TODO: Реализуйте сравнение по Urgent так, чтобы false шло раньше true (через cmp.Compare).
		// bool не входит в cmp.Ordered: сначала приведите Urgent к числу (false → 0, true → 1).
		mapToInt := map[bool]int{true: 1, false: 0}
		if c := cmp.Compare(mapToInt[a.Urgent], mapToInt[b.Urgent]); c != 0 {
			return c
		}

		if c := cmp.Compare(a.Title, b.Title); c != 0 {
			return c
		}

		// TODO: Добавьте корректный третий критерий сравнения по ID по возрастанию (через cmp.Compare).
		return cmp.Compare(a.ID, b.ID)
	})

	return out
}
