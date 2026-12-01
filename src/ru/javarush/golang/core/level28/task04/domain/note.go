package domain

type Note struct {
	ID    int
	Title string
}

func NewNote(id int, title string) (Note, error) {
	// TODO: Добавьте валидацию: пустой title должен приводить к ошибке.
	return Note{
		ID:    id,
		Title: title,
	}, nil
}
