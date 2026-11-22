package main

/*
Представьте “дерево операций”: у вас есть родительский запрос (например, обработка команды пользователя), а внутри него —
дочерняя подзадача (например, чтение данных). Если отменить родителя, дочерняя операция тоже должна считаться отменённой —
иначе система будет делать работу “в никуда”.

Напишите программу, которая показывает это поведение. Создайте parentCtx, parentCancel := context.WithCancel(context.Background()),
затем childCtx, childCancel := context.WithCancel(parentCtx).

Выведите Err() обоих контекстов до отмены, затем отмените родительский контекст вызовом parentCancel(), и выведите Err()
обоих контекстов после отмены.

Формат вывода (4 строки):
- parent before: <nil>
- child before: <nil>
- parent after: context canceled
- child after: context canceled

Обе функции отмены должны быть поставлены на defer сразу после создания соответствующего контекста.
*/

import (
	"context"
	"fmt"
)

func main() {
	parentCtx, parentCancel := context.WithCancel(context.Background())
	defer parentCancel()

	childCtx, childCancel := context.WithCancel(parentCtx)
	defer childCancel()

	fmt.Printf("parent before: %v\n", parentCtx.Err())
	fmt.Printf("child before: %v\n", childCtx.Err())

	// TODO: Явно отмените родительский контекст (вызовите parentCancel()) строго между выводом before и after.
	parentCancel()

	// TODO: Выведите Err() обоих контекстов после отмены (2 строки) в требуемом формате и порядке.
	fmt.Println("parent after:", parentCtx.Err())
	fmt.Println("child after:", childCtx.Err())
}
