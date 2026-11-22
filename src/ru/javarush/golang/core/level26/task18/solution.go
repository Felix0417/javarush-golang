package main

import (
	"context"
	"fmt"
)

/*
Представьте, что вы запускаете операцию (например, загрузку данных), но пользователь нажимает "Отмена". В Go это часто
делается через context.WithCancel: пока вы не вызвали cancel(), ошибка контекста пустая, а после отмены Err() становится
context canceled.

Напишите программу, которая создаёт отменяемый контекст через context.WithCancel(context.Background()). Выведите ctx.Err()
до отмены и после отмены — каждая строка с подписью.

Формат вывода должен быть строго таким (две строки):
before: <nil>
after: context canceled

Функцию cancel нужно вызвать вручную между двумя печатями. Дополнительно cancel должен быть поставлен на defer сразу
после создания контекста (даже если вы вызываете его вручную).
*/

func main() {
	// TODO: Создайте отменяемый контекст через context.WithCancel(context.Background()) и получите пару значений (ctx, cancel).
	// TODO: Сразу после создания контекста поставьте defer cancel() (между созданием контекста и defer не должно быть никаких действий).
	// TODO: До явного вызова cancel() выведите ctx.Err() строго в формате: before: <nil>
	// TODO: Между первой и второй печатью сделайте явный ручной вызов cancel() (не только через defer).
	// TODO: После ручного вызова cancel() выведите ctx.Err() строго в формате: after: context canceled
	// TODO: Программа должна вывести ровно 2 строки, не должна использовать goroutine и не должна читать данные из stdin.

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	fmt.Println("before:", ctx.Err())

	cancel()
	fmt.Println("after:", ctx.Err())

}
