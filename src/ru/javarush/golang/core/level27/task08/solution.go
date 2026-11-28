package main

/*
Вы пишете мини-очистку для списка тегов: пользователь мог ввести одно и то же слово несколько раз, но в итоговом отчёте
нужно оставить только первые появления — в том же порядке, как они пришли. Сортировать нельзя, потому что порядок важен;
зато можно помечать “уже видели” через map.

Реализуйте обобщённую функцию Unique, которая принимает слайс и возвращает новый слайс без повторов, сохраняя порядок
первых вхождений. Для отслеживания уже встреченных элементов используйте map[T]struct{} — это требует, чтобы T был comparable.

Программа должна читать из stdin: число n и затем n слов (строк без пробелов). Программа должна вывести уникальные слова
в исходном порядке, разделяя их одним пробелом.
*/

import (
	"bufio"
	"fmt"
	"os"
)

// Unique возвращает новый слайс элементов.
// TODO: Реализуйте удаление повторов с сохранением порядка первых вхождений (без сортировки).
// TODO: Для отслеживания уже встреченных элементов используйте map[T]struct{}.
func Unique[T comparable](xs []T) []T {
	seen := make(map[T]struct{}, len(xs))
	res := make([]T, 0, len(xs))

	for _, x := range xs {
		// TODO: Добавляйте элемент в res только если он встречается впервые.
		if _, ok := seen[x]; ok {
			continue
		}
		seen[x] = struct{}{}
		res = append(res, x)
	}

	return res
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	var n int
	fmt.Fscan(in, &n)

	words := make([]string, n)
	for i := 0; i < n; i++ {
		fmt.Fscan(in, &words[i])
	}

	uniq := Unique(words)

	for i, w := range uniq {
		if i > 0 {
			fmt.Fprint(out, " ")
		}
		fmt.Fprint(out, w)
	}
	fmt.Fprintln(out)
}
