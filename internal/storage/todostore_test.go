package storage_test

import (
	"log"
	"os"
	"reflect"
	"testing"

	"github.com/bchirgwin/todo-app/internal/storage"
	_ "github.com/bchirgwin/todo-app/internal/testing_init"
	"github.com/bchirgwin/todo-app/internal/todos"
)

func setupSliceStore() (storage.TodoStore, func()) {
	filename := ".\\testdata\\todos-slice.json"
	err := os.Remove(filename)
	if err != nil {
		log.Printf("file not found %s\n", filename)
	}
	s, cleanup := storage.NewSliceStore(filename)
	return storage.TodoStore(s), cleanup
}

func setupMapStore() (storage.TodoStore, func()) {
	filename := ".\\testdata\\todos-map.json"
	err := os.Remove(filename)
	if err != nil {
		log.Printf("file not found %s\n", filename)
	}
	m, cleanup := storage.NewMapStore(filename)
	return storage.TodoStore(m), cleanup
}

func setupSqliteStore() (storage.TodoStore, func()) {
	filename := ".\\testdata\\todos.db"
	err := os.Remove(filename)
	if err != nil {
		log.Printf("file not found %s\n", filename)
	}
	store, cleanup := storage.NewSqliteStore(filename)
	return storage.TodoStore(store), cleanup
}

type store struct {
	name  string
	setup func() (storage.TodoStore, func())
}

func storesSetup() []store {
	stores := []store{
		{name: "SliceStore", setup: setupSliceStore},
		{name: "MapStore", setup: setupMapStore},
		{name: "SqliteStore", setup: setupSqliteStore},
	}
	return stores
}

func TestSave(t *testing.T) {

	stores := storesSetup()
	for _, tt := range stores {
		t.Run(tt.name, func(t *testing.T) {
			store, cleanup := tt.setup()
			if cleanup != nil {
				defer cleanup()
			}
			todo := todos.NewTodo("Learn Go")
			id, err := store.Save(todo)
			if err != nil {
				t.Errorf("Save failed: %v", err)
			}
			if id != 1 {
				t.Errorf("got %d, want %d", id, 1)
			}
		})
	}
}

func TestGet(t *testing.T) {

	stores := storesSetup()
	for _, tt := range stores {
		t.Run(tt.name, func(t *testing.T) {
			store, cleanup := tt.setup()
			if cleanup != nil {
				defer cleanup()
			}
			todo := todos.NewTodo("Learn Go")

			id, err := store.Save(todo)
			if err != nil {
				t.Errorf("Save failed: %v", err)
			}
			todo, ok := store.Get(id)
			if !ok {
				t.Fatalf("%d not found", id)
			}
			want := todos.Todo{
				Id:        1,
				Title:     "Learn Go",
				Completed: false,
			}
			if reflect.DeepEqual(todo, want) == false {
				t.Fatalf("got %v, want %v", todo, want)
			}
		})
	}
}

func TestDelete(t *testing.T) {
	store, cleanup := setupSqliteStore()
	if cleanup != nil {
		defer cleanup()
	}
	todo := todos.NewTodo("Learn Go")

	id, err := store.Save(todo)
	if err != nil {
		t.Errorf("Save failed: %v", err)
	}
	err = store.Delete(id)
	if err != nil {
		t.Errorf("Delete failed: %v", err)
	}
	_, ok := store.Get(id)
	if ok {
		t.Fatalf("%d found after delete", id)
	}
}

func TestList(t *testing.T) {
	store, cleanup := setupSqliteStore()
	if cleanup != nil {
		defer cleanup()
	}

	want := []todos.Todo{
		{Id: 1, Title: "Learn Go", Completed: false},
		{Id: 2, Title: "Learn Templ", Completed: false},
		{Id: 3, Title: "Learn htmx", Completed: false},
		{Id: 4, Title: "Learn Alpinejs", Completed: false},
		{Id: 5, Title: "Learn Sqlite", Completed: false},
	}

	for _, w := range want {
		todo := todos.NewTodo(w.Title)
		_, err := store.Save(todo)
		if err != nil {
			t.Errorf("Save failed: %v", err)
		}
	}

	items := store.List()

	if len(items) != len(want) {
		t.Errorf("got %v, want %v", len(items), len(want))
	}
	if !reflect.DeepEqual(items, want) {
		t.Errorf("got %v, want %v", items, want)
	}
}

func TestComplete(t *testing.T) {
	store, cleanup := setupSqliteStore()
	defer cleanup()

	want := []todos.Todo{
		{Id: 1, Title: "Learn Go", Completed: false},
		{Id: 2, Title: "Learn Templ", Completed: false},
		{Id: 3, Title: "Learn htmx", Completed: true},
		{Id: 4, Title: "Learn Alpinejs", Completed: false},
		{Id: 5, Title: "Learn Sqlite", Completed: false},
	}

	for _, w := range want {
		todo := todos.NewTodo(w.Title)
		_, err := store.Save(todo)
		if err != nil {
			t.Errorf("Save failed: %v", err)
		}
	}
	err := store.Complete(3, true)
	if err != nil {
		t.Errorf("Complete failed: %v", err)
	}
	items := store.List()
	if !reflect.DeepEqual(items, want) {
		t.Errorf("got %v, want %v", items, want)
	}

	// verify toggled false
	err = store.Complete(3, false)
	if err != nil {
		t.Errorf("Complete failed: %v", err)
	}
	items = store.List()
	want[2].Completed = false
	if !reflect.DeepEqual(items, want) {
		t.Errorf("got %v, want %v", items, want)
	}
}

func TestReadSliceStore(t *testing.T) {
	s, cleanup := storage.NewSliceStore(".\\testdata\\slice-read.json")
	if cleanup != nil {
		defer cleanup()
	}

	want := []todos.Todo{
		{Id: 1, Title: "Learn Go", Completed: false},
	}
	items := s.List()
	if !reflect.DeepEqual(items, want) {
		t.Errorf("got %v, want %v", items, want)
	}
}

func TestReadEmptySliceStore(t *testing.T) {
	s, cleanup := storage.NewSliceStore(".\\testdata\\slice-empty.json")
	if cleanup != nil {
		defer cleanup()
	}

	want := []todos.Todo{}
	items := s.List()
	if !reflect.DeepEqual(items, want) {
		t.Errorf("got %v, want %v", items, want)
	}
}

func TestReadMapStore(t *testing.T) {
	m, cleanup := storage.NewMapStore(".\\testdata\\map-read.json")
	if cleanup != nil {
		defer cleanup()
	}

	want := []todos.Todo{
		{Id: 1, Title: "Learn Go", Completed: false},
	}
	items := m.List()
	if !reflect.DeepEqual(items, want) {
		t.Errorf("got %v, want %v", items, want)
	}
}
