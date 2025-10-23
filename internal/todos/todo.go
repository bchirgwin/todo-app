package todos

type Todo struct {
	Id        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

func NewTodo(title string) Todo {
	return Todo{
		Id:        0,
		Title:     title,
		Completed: false,
	}
}
