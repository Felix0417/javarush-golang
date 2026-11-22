package main

/*
Вы подключились к проекту, где почти всё завязано на context: запросы, операции, отмена. Но прежде чем управлять сложными
сценариями, полезно увидеть базовую вещь: у “пустых” контекстов нет причины для ошибки, поэтому Err() у них должен быть nil.

Напишите программу, которая создаёт два контекста: context.Background() и context.TODO(). Для каждого контекста выведите
на отдельной строке значение Err() с понятной подписью, чтобы было видно, что оба “чистые”.

Формат вывода должен быть строго таким (две строки, порядок важен):
background err: <nil>
todo err: <nil>
*/

import (
	"context"
	"fmt"
)

func main() {
	// TODO: Создайте два контекста: context.Background() и context.TODO()

	bg := context.Background()
	td := context.TODO()

	// TODO: Для каждого контекста вызовите Err() и выведите результат в stdout
	// TODO: Формат вывода должен быть строго:
	// TODO: background err: <nil>
	// TODO: todo err: <nil>

	fmt.Println("background err:", bg.Err())
	fmt.Println("todo err:", td.Err())
}
