package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"slices"
	"sync"

	"github.com/bchirgwin/todo-app/internal/todos"
)

// SliceStore is a struct for storing todos in a slice.
type SliceStore struct {
	Items    []todos.Todo `json:"items"`
	filename string
	sync.RWMutex
}

// NewSliceStore creates and initializes a SliceStore
// returns a Pointer to SliceStore as Items slice could be large
func NewSliceStore(filename string) (*SliceStore, func()) {
	s := &SliceStore{
		Items:    []todos.Todo{}, // initialize Items slice
		filename: filename,
	}
	s.read()
	return s, nil
}

// Save Todo appended to slice and persists out to filename.
func (s *SliceStore) Save(t todos.Todo) (int, error) {
	if t.Id == 0 {
		t.Id = s.getNextId()
	}
	s.Lock()
	defer s.Unlock()
	s.Items = append(s.Items, t)
	s.write()
	return t.Id, nil
}

// Get returns the todo with id if found and true.
// An empty todo and false returned if not found
func (s *SliceStore) Get(id int) (todos.Todo, bool) {
	s.RLock()
	defer s.RUnlock()
	i := slices.IndexFunc(s.Items, func(todo todos.Todo) bool {
		return todo.Id == id
	})
	if i == -1 {
		return todos.Todo{}, false
	}
	return s.Items[i], true
}

// getNextId returns the MaxId in use + 1.
func (s *SliceStore) getNextId() int {
	if len(s.Items) == 0 {
		return 1
	}
	result := 0
	for _, todo := range s.Items {
		result = max(result, todo.Id)
	}
	return result + 1
}

// Delete removes the todo with id
func (s *SliceStore) Delete(id int) error {
	s.Lock()
	defer s.Unlock()
	s.Items = slices.DeleteFunc(s.Items, func(todo todos.Todo) bool {
		return todo.Id == id
	})
	s.write()
	return nil
}

// List gets a slice of all todos.
func (s *SliceStore) List() []todos.Todo {
	s.RLock()
	defer s.RUnlock()
	return s.Items
}

// Complete updates a todo to be complete or incomplete.
func (s *SliceStore) Complete(id int, complete bool) error {
	s.Lock()
	defer s.Unlock()
	i := slices.IndexFunc(s.Items, func(todo todos.Todo) bool {
		return todo.Id == id
	})

	s.Items[i].Completed = complete
	s.write()
	return nil
}

// write persists todo slice to file as JSON
func (s *SliceStore) write() {
	itemsJSON, err := json.Marshal(s.Items)
	if err != nil {
		log.Fatal(fmt.Errorf("error writing slice todos: %w", err))
	}
	err = os.WriteFile(s.filename, itemsJSON, 0644)
	if err != nil {
		log.Fatal(err)
	}
}

// read load persisted data from JSON file
func (s *SliceStore) read() {
	itemsJSON, err := os.ReadFile(s.filename)
	if err != nil {
		if  errors.Is (err, os.ErrNotExist) {
			return
		}
		log.Fatal(err)
	}
	err = json.Unmarshal(itemsJSON, &s.Items)
	if err != nil {
		log.Fatal(err)
	}
}
