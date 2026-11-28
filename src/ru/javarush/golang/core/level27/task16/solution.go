package main

/*
Представьте, что вы собираете очередь работ для маленького планировщика: у каждой работы есть название и приоритет.
Вы хотите отсортировать список так, чтобы сначала шли самые “лёгкие/обычные” по приоритету, а при равном приоритете — в
алфавитном порядке. И при этом без самодельной “мини-stdlib”: только стандартные slices и cmp.

Опишите структуру Job с полями Title string, Priority int.

Напишите программу, которая читает n, затем n записей в формате priority title, где title — одно слово. Программа должна
отсортировать список по возрастанию Priority. Если приоритеты равны, элементы должны быть отсортированы по Title
лексикографически по возрастанию.

Сортировка должна быть реализована через стандартные пакеты cmp и slices: используйте slices.SortFunc, а внутри
компаратора — cmp.Compare.

После сортировки программа должна вывести элементы построчно в формате priority title.
*/
import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"slices"
)

type Job struct {
	Title    string
	Priority int
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	var n int
	fmt.Fscan(in, &n)

	jobs := make([]Job, n)
	for i := 0; i < n; i++ {
		fmt.Fscan(in, &jobs[i].Priority, &jobs[i].Title)
	}

	slices.SortFunc(jobs, func(a, b Job) int {
		// TODO: Реализуйте компаратор для сортировки jobs через cmp.Compare:
		// TODO: 1) по Priority по возрастанию
		// TODO: 2) если Priority равны — по Title лексикографически по возрастанию
		// TODO: Верните отрицательное/0/положительное число (контракт slices.SortFunc).
		if v := cmp.Compare(a.Priority, b.Priority); v != 0 {
			return v
		}

		return cmp.Compare(a.Title, b.Title)
	})

	for _, j := range jobs {
		fmt.Fprintf(out, "%d %s\n", j.Priority, j.Title)
	}
}
