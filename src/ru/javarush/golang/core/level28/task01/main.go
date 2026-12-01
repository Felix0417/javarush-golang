package main

/*
Вы пишете маленький сервис для клуба, где каждому участнику нужен “паспорт” в системе: числовой ID, имя и возраст.
Команда договорилась о важном правиле: доменная модель должна быть “чистой” — никаких fmt.Println, никаких чтений из
консоли. Домен только проверяет данные и создаёт сущность, а ввод/вывод остаётся снаружи, в main.

Сделайте пакет "domain" с файлом "domain/user.go". В нём опишите структуру User с полями ID (int), Name (string), Age (int).

Добавьте функцию‑конструктор NewUser(id int, name string, age int) (User, error). Она должна возвращать ошибку, если name
пустая строка или age меньше 0. Ошибки валидации оформите как экспортируемые переменные
(например, ErrEmptyName, ErrNegativeAge) через errors.New.

В main.go прочитайте из stdin три значения: id, name, age. Затем создайте пользователя через domain.NewUser. При успехе
программа должна вывести строку вида: created: <id> <name> <age>. При ошибке программа должна вывести: error: <текст ошибки>.
*/

import (
	"domain"
	"fmt"
	"os"
)

func main() {
	// Ввод/вывод живёт здесь, домен — в пакете domain.
	var id int
	var name string
	var age int
	fmt.Fscan(os.Stdin, &id, &name, &age)

	user, err := domain.NewUser(id, name, age)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Printf("created: %d %s %d\n", user.ID, user.Name, user.Age)
}
