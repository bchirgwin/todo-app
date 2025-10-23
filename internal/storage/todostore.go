// Package storage is used to persist data
package storage

import (
	"log"
	"os"

	"github.com/bchirgwin/todo-app/internal/todos"
)

// TodoStore is the contract to implement
// persisting todos
type TodoStore interface {
	Save(todo todos.Todo) (int, error)
	Get(key int) (todos.Todo, bool)
	Delete(key int) error // Remove error
	List() []todos.Todo
	Complete(key int, complete bool) error
}



// ResetDb is a function to delete the persisted storage file
func ResetDb(filename string) {
	err := os.Remove(filename)
	if err != nil {
		log.Printf("Could not remove %s\n", filename)
	}
}