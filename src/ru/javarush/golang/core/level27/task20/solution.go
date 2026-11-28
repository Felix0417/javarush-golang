package main

/*
Вы пишете консольный “мини-отчёт по покупкам”. На вход приходит список покупок: категория и цена. Вам нужно разложить
покупки по категориям (как в нормальной аналитике), внутри каждой категории отсортировать цены, затем посчитать суммы по
категориям. А ещё вы хотите вывести общий итог TOTAL, но так, чтобы исходная мапа сумм не менялась — потому что в реальном
коде это часто вопрос доверия к данным и отсутствия побочных эффектов.

Описать тип Purchase с полями: Category (string) и Price (int).

Реализуйте generic-функцию GroupBy[T any, K comparable](xs []T, key func(T) K) map[K][]T, которая группирует элементы по
ключу.

Далее напишите программу, которая читает N, затем N покупок (Category и Price). Программа должна:
- сгруппировать покупки по Category через GroupBy,
- для каждой категории отсортировать цены по возрастанию (используйте slices.Sort для []int),
- посчитать суммы по категориям в map[string]int,
- создать копию суммы через maps.Clone и добавить в копию ключ "TOTAL" со значением суммы по всем категориям,
- а затем вывести суммы из копии в стабильном порядке категорий (ключи предварительно отсортированы).
*/

import (
	"bufio"
	"fmt"
	"maps"
	"os"
	"slices"
)

// Используем generic-пакеты slices/maps из стандартной библиотеки (Go 1.21+)

// Purchase — одна покупка: категория и цена.
type Purchase struct {
	Category string
	Price    int
}

// GroupBy группирует элементы xs по ключу, вычисляемому функцией key.
func GroupBy[T any, K comparable](xs []T, key func(T) K) map[K][]T {
	// TODO: Реализуйте группировку элементов xs по ключу key.
	// Подсказка по контракту: результат — map, где каждому ключу соответствует слайс элементов с этим ключом.
	copyMap := make(map[K][]T)
	for _, x := range xs {
		k := key(x)
		copyMap[k] = append(copyMap[k], x)
	}
	return copyMap
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	var n int
	fmt.Fscan(in, &n)

	purchases := make([]Purchase, n)
	for i := 0; i < n; i++ {
		fmt.Fscan(in, &purchases[i].Category, &purchases[i].Price)
	}

	grouped := GroupBy(purchases, func(p Purchase) string { return p.Category })

	// Суммы по категориям.
	sums := make(map[string]int, len(grouped))
	total := 0

	for category, ps := range grouped {
		// TODO: Для каждой категории соберите цены покупок в []int, отсортируйте через slices.Sort и посчитайте сумму.
		// TODO: Увеличьте total на сумму текущей категории.
		prices := make([]int, 0, len(ps))
		for _, p := range ps {
			prices = append(prices, p.Price)
		}
		slices.Sort(prices)

		for _, price := range prices {
			total += price
			sums[category] += price
		}
	}

	// TOTAL добавляем только в копию, чтобы исходная map не менялась (без побочных эффектов).
	sumsWithTotal := maps.Clone(sums)
	// TODO: Добавьте ключ TOTAL только в sumsWithTotal со значением общей суммы по всем категориям.
	sumsWithTotal["TOTAL"] = total

	// Стабильный вывод: ключи сортируем заранее.
	keys := make([]string, 0, len(sumsWithTotal))
	for k := range sumsWithTotal {
		keys = append(keys, k)
	}
	slices.Sort(keys)

	for _, k := range keys {
		fmt.Fprintf(out, "%s %d\n", k, sumsWithTotal[k])
	}
}
