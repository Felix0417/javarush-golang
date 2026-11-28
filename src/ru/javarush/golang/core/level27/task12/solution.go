package main

/*
У вас есть “таблица настроек” map[string]int. Перед серией обновлений вы делаете снимок, чтобы потом понять: что-то
реально изменилось или всё осталось прежним. А когда печатаете итог — порядок должен быть предсказуемым, потому что
случайный порядок обхода map ломает сравнение глазами.

Напишите программу, которая читает число m, затем m пар key (строка без пробелов) и value (int) и формирует map[string]int.
Затем программа делает снимок мапы через maps.Clone, читает число q и ещё q пар key/value и применяет эти обновления к
исходной мапе (значение по ключу перезаписывается).

После этого программа должна вывести: в первой строке UNCHANGED, если мапа после обновлений равна снимку (maps.Equal),
иначе CHANGED. Затем нужно вывести все пары итоговой мапы в стабильном порядке по возрастанию ключа: key пробел value.
Для стабильного вывода получите ключи через maps.Keys, отсортируйте их и печатайте значения по отсортированным ключам.
*/

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
)

func main() {
	var m int
	fmt.Scan(&m)

	settings := make(map[string]int, m)
	for i := 0; i < m; i++ {
		var key string
		var value int
		fmt.Scan(&key, &value)
		settings[key] = value
	}

	// Снимок состояния ДО обновлений.
	snapshot := maps.Clone(settings)

	var q int
	fmt.Scan(&q)
	for i := 0; i < q; i++ {
		var key string
		var value int
		fmt.Scan(&key, &value)

		// TODO: примените обновление к settings — значение по ключу должно перезаписываться
		settings[key] = value
	}

	// maps.Equal должен определять, изменились ли настройки относительно snapshot.
	// TODO: выведите UNCHANGED если settings равна snapshot, иначе CHANGED
	if maps.Equal(settings, snapshot) {
		fmt.Println("UNCHANGED")
	} else {
		fmt.Println("CHANGED")
	}

	// Для печати нужно получить ключи через maps.Keys.
	keys := slices.Collect(maps.Keys(settings))

	slices.SortFunc(keys, cmp.Compare[string])

	for _, key := range keys {
		fmt.Println(key, settings[key])
	}
}
