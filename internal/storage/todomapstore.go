package storage

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"sync"

	"github.com/bchirgwin/todo-app/internal/todos"
)

type MapStore struct {
	Items    map[int]todos.Todo
	filename string
	sync.RWMutex
}

func NewMapStore(filename string) (*MapStore, func()) {

	m := &MapStore{
		Items:    make(map[int]todos.Todo), // initialize Items Map
		filename: filename,
	}
	m.read()
	return m, nil
}

func (m *MapStore) Save(t todos.Todo) (int, error) {

	if t.Id == 0 {
		t.Id = m.getNextId()
	}

	m.Lock()
	defer m.Unlock()
	m.Items[t.Id] = t
	m.write()
	return t.Id, nil
}

func (m *MapStore) Get(key int) (todos.Todo, bool) {
	m.RLock()
	defer m.RUnlock()
	item, ok := m.Items[key]
	return item, ok
}

func (m *MapStore) getNextId() int {
	if len(m.Items) == 0 {
		return 1
	}
	result := 0
	for _, todo := range m.Items {
		result = max(result, todo.Id)
	}
	return result + 1
}

func (m *MapStore) Delete(key int) error {
	delete(m.Items, key)
	m.write()
	return nil
}

func (m *MapStore) List() []todos.Todo {
	t := []todos.Todo{}
	m.RLock()
	defer m.RUnlock()
	for _, v := range m.Items {
		t = append(t, v)
	}
	return t
}


func (m *MapStore) Complete(id int, complete bool) error {
	m.Lock()
	defer m.Unlock()

	item, ok := m.Items[id]
	if !ok {
		return errors.New("item not found")
	}

	item.Completed = complete
	m.write()
	return nil
}

func (m *MapStore) write() {
	itemsJson, err := json.Marshal(m.Items)
	if err != nil {
		log.Println("error writing slice todos: ", err)
	}
	err = os.WriteFile(m.filename, itemsJson, 0644)
	if err != nil {
		log.Fatal(err)
	}
}

func (m *MapStore) read() {
	itemsJson, err := os.ReadFile(m.filename)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return
		}
		log.Fatal(err)
	}
	err = json.Unmarshal(itemsJson, &m.Items)
	if err != nil {
		log.Fatal(err)
	}
}
