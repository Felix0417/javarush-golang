package memstore

import "storestat/adapters/memstore/internal/stats"

// Store — простое in-memory хранилище для demo-режима.
type Store struct {
	values []string
}

// Add сохраняет значение и увеличивает внутренний счётчик через internal/stats.
func (s *Store) Add(value string) {
	stats.IncAdd()
	s.values = append(s.values, value)
}

// AddCount возвращает значение счётчика, не раскрывая статистику напрямую.
func (s *Store) AddCount() int {
	return stats.AddCount()
}
