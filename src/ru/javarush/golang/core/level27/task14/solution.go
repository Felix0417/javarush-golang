package main

/*
Вы делаете простую систему фильтрации: у записи есть набор тегов, и пользователь спрашивает "есть ли тут такой тег?".
Вместо того чтобы писать свою "супер-утилиту Contains", вы хотите воспользоваться тем, что уже есть в стандартной
библиотеке — это и быстрее, и понятнее.

Напишите программу, которая читает из stdin число m, затем m строк (теги), затем одну строку queryTag. Программа должна
определить, встречается ли queryTag среди тегов, и вывести YES, если встречается, иначе NO.

Для поиска используйте пакет slices и функцию slices.Contains.

Пример ввода:
3
go cli study
cli

Пример вывода:
YES
*/

import (
	"fmt"
	"slices"
)

func main() {
	var m int
	fmt.Scan(&m)

	// Храним теги в слайсе ровно длины m.
	tags := make([]string, m)
	for i := 0; i < m; i++ {
		fmt.Scan(&tags[i]) // читаем как токены
	}

	var queryTag string
	fmt.Scan(&queryTag)

	// TODO: Реализуйте проверку наличия queryTag в tags через slices.Contains и сохраните результат в found.
	// TODO: Убедитесь, что по результату found печатается YES/NO строго по условию задачи.
	found := slices.Contains(tags, queryTag)

	if found {
		fmt.Print("YES")
	} else {
		fmt.Print("NO")
	}
}
