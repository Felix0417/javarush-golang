package main

/*
Вы делаете in‑memory хранилище для демо‑режима и хотите считать, сколько раз в него добавляли значения. Но счётчик — это
служебная деталь, и вы не хотите, чтобы кто-то из других пакетов мог импортировать “внутреннюю статистику” и крутить её
руками. Поэтому статистика живёт в adapters/memstore/internal/..., а наружу торчат только методы Store.

Соберите проект с пакетами cmd/storestat, app и adapters/memstore. Внутри adapters/memstore создайте
пакет adapters/memstore/internal/stats.

Пакет internal/stats должен хранить счётчик операций Add и иметь функции IncAdd() и AddCount() int. Пакет adapters/memstore
должен экспортировать тип Store и методы Add(value string) и AddCount() int. Метод Add увеличивает внутренний счётчик
через internal/stats и сохраняет value в слайс внутри Store.

Пакет app должен содержать функцию RunDemo() int, которая создаёт Store, делает три Add и возвращает итоговый AddCount.
cmd/storestat вызывает app.RunDemo и печатает ADDED: <число>.
*/

import (
	"fmt"

	"storestat/app"
)

func main() {
	fmt.Printf("ADDED: %d\n", app.RunDemo())
}
