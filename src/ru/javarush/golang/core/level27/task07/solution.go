package main

/*
Вы делаете простую “проверку доступа”: есть ли нужное число среди введённых. Так как сравнивать элементы нужно через ==,
разрешены только сравнимые типы — и это как раз повод закрепить constraint comparable.

Напишите обобщённую функцию Contains, которая ищет значение v в слайсе xs и возвращает true, если элемент найден. Внутри
функции должно использоваться сравнение через ==, поэтому параметр типа T должен иметь ограничение comparable.

Программа должна читать из stdin: число n, затем n целых чисел, затем целевое число x. После этого программа должна
вывести "YES", если x содержится среди введённых чисел, иначе "NO".
*/

import (
	"bufio"
	"fmt"
	"os"
)

// Contains ищет v в xs через ==, поэтому T обязан быть comparable.
func Contains[T comparable](xs []T, v T) bool {
	// TODO: Реализуйте перебор всех элементов xs и сравнение каждого с v через оператор ==.
	// TODO: Функция должна вернуть true при первом совпадении и false, если совпадений нет.
	for _, val := range xs {
		if val == v {
			return true
		}
	}
	return false
}

func main() {
	in := bufio.NewReader(os.Stdin)

	var n int
	fmt.Fscan(in, &n)

	xs := make([]int, n)
	for i := 0; i < n; i++ {
		fmt.Fscan(in, &xs[i])
	}

	var x int
	fmt.Fscan(in, &x)

	// Тип T выводится по аргументам: без Contains[int](...).
	if Contains(xs, x) {
		fmt.Println("YES")
	} else {
		fmt.Println("NO")
	}
}
