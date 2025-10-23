package server

import (
	"context"
	"net/http"

	"github.com/bchirgwin/todo-app/internal/views"
)

func HandleHelloWorld(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello World"))
}

func HandleHelloWorldPage(w http.ResponseWriter, r *http.Request) {
	component := views.HelloWorld()
	err := component.Render(context.Background(), w)
	if err != nil {
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
		return
	}
}
