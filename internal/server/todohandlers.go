package server

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"github.com/bchirgwin/todo-app/internal/components"
	"github.com/bchirgwin/todo-app/internal/storage"
	"github.com/bchirgwin/todo-app/internal/todos"
	"github.com/bchirgwin/todo-app/internal/views"
)

type HomeHandler struct {
	TodoStore  storage.TodoStore
	storeClose func()
}

func (s *Server) HandleHome(w http.ResponseWriter, r *http.Request) {
	tasks := s.TodoStore.List()

	component := views.Todos(tasks)
	err := component.Render(context.Background(), w)
	if err != nil {
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
		return
	}
}

func (s *Server) HandleToggleCompleted(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	name := fmt.Sprintf("todo-%s", id)
	value := r.FormValue(name) != ""

	//log.Printf("/todos/{id}/completed: id=%s name=%s value=%t\n", id, name, value)

	idInt, err := strconv.Atoi(id)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	s.TodoStore.Complete(idInt, value)
	todo, ok := s.TodoStore.Get(idInt)
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	component := components.TodoItem(id, todo.Title, todo.Completed)
	err = component.Render(context.Background(), w)
	if err != nil {
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
		return
	}
}

func (s *Server) HandleAddTodo(w http.ResponseWriter, r *http.Request) {
	title := r.FormValue("new-todo")

	todo := todos.NewTodo(title)
	id, err := s.TodoStore.Save(todo)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}

	todo, ok := s.TodoStore.Get(id)
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	component := components.TodoItem(strconv.Itoa(todo.Id), todo.Title, todo.Completed)
	err = component.Render(context.Background(), w)
	if err != nil {
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
		return
	}
}

func (s *Server) HandleDeleteTodo(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	idInt, err := strconv.Atoi(id)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	err = s.TodoStore.Delete(idInt)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
