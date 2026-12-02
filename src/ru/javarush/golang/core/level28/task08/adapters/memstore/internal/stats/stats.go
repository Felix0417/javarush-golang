package stats

// addCount — служебная статистика (не экспортируем наружу).
var addCount int

// IncAdd увеличивает счётчик операций Add.
func IncAdd() {
	// TODO: Увеличьте внутренний счётчик операций Add (переменная addCount), не экспортируя его наружу.
	addCount++
}

// AddCount возвращает текущее значение счётчика Add.
func AddCount() int {
	// TODO: Верните текущее значение внутреннего счётчика операций Add.
	return addCount
}
