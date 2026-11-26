package main

/*
Вы делаете простую проверку для турнира: в списке зарегистрированных номеров нужно быстро понять, есть ли там "целевой
жетон". Никаких хитростей и оптимизационных структур — просто честный просмотр списка, потому что это тренировка
на comparable и оператор ==.

Напишите generic-функцию Contains, которая определяет, есть ли значение targetNumber в слайсе numbers. Так как внутри
требуется сравнение элементов через ==, функция должна иметь ограничение comparable для параметра типа.

Программа должна читать из stdin: целое число n, затем n целых чисел, затем целое число target. После этого программа
должна вывести в stdout "YES", если target встречается среди введённых чисел, иначе "NO".

Пример:
Ввод:
5
1 3 5 7 5
Вывод:
YES
*/

import (
	"bufio"
	"fmt"
	"os"
)

// Contains проверяет, есть ли значение v в слайсе xs.
// Ограничение comparable нужно, чтобы можно было сравнивать через ==.
func Contains[T comparable](xs []T, v T) bool {
	// TODO: Реализуйте линейный поиск значения v в слайсе xs через цикл for.
	// TODO: Нельзя использовать map и нельзя сортировать данные.
	// TODO: Нужно вернуть true при первом совпадении, иначе false.

	if len(xs) == 0 {
		return false
	}

	//return slices.Contains(xs, v)

	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	var n int
	fmt.Fscan(in, &n)

	numbers := make([]int, n)
	for i := 0; i < n; i++ {
		fmt.Fscan(in, &numbers[i])
	}

	var target int
	fmt.Fscan(in, &target)

	// Вызов без явного указания параметра типа: компилятор выведет его сам.
	if Contains(numbers, target) {
		fmt.Fprintln(out, "YES")
	} else {
		fmt.Fprintln(out, "NO")
	}
}
