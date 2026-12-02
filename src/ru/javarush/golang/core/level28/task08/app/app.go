package app

import "storestat/adapters/memstore"

// RunDemo запускает демо-сценарий: 3 добавления и возврат итогового счётчика.
func RunDemo() int {
	var s memstore.Store

	s.Add("one")
	s.Add("two")
	s.Add("three")

	return s.AddCount()
}
