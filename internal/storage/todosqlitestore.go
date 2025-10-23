package storage

import (
	"database/sql"
	"log"
	"sync"

	"github.com/bchirgwin/todo-app/internal/todos"
	_ "github.com/glebarez/go-sqlite"
)

type SqliteStore struct {
	db *sql.DB
	sync.RWMutex
}

func CreateTables(s *SqliteStore) {
	s.Lock()
	defer s.Unlock()
	_, err := s.db.Exec("CREATE TABLE IF NOT EXISTS todos (id INTEGER PRIMARY KEY, text TEXT, completed BOOLEAN)")
	if err != nil {
		log.Fatal(err)
	}
}

func NewSqliteStore(filename string) (*SqliteStore, func()) {

	db, err := sql.Open("sqlite", filename)
	if err != nil {
		log.Fatal(err)
	}

	s := &SqliteStore{
		db: db,
	}

	CreateTables(s)
	return s, func() {
		if db != nil {
			err := db.Close()
			if err != nil {
				log.Fatal(err)
			}
		}
	}

}

func (s *SqliteStore) Save(t todos.Todo) (int, error) {
	const insert = "INSERT INTO todos ( text, completed) VALUES ( ?, ?);"

	stmt, err := s.db.Prepare(insert)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()
	result, err := stmt.Exec(t.Title, t.Completed)
	if err != nil {
		log.Fatal(err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	return int(id), nil
}

func (s *SqliteStore) Get(key int) (todos.Todo, bool) {
	sql := "SELECT id, text, completed FROM todos WHERE id = ?;"

	stmt, err := s.db.Prepare(sql)
	if err != nil {
		log.Fatal(err)
	}
	defer stmt.Close()
	row := stmt.QueryRow(key)
	t := &todos.Todo{}

	err = row.Scan(&t.Id, &t.Title, &t.Completed)
	if err != nil {
		return *t, false
	}
	return *t, true
}

func (s *SqliteStore) Delete(key int) error {
	sql := "DELETE FROM todos WHERE id = ?;"
	stmt, err := s.db.Prepare(sql)
	if err != nil {
		return err
	}
	defer stmt.Close()
	_, err = stmt.Exec(key)
	if err != nil {
		return err
	}
	return nil
}

func (s *SqliteStore) List() []todos.Todo {

	sql := "SELECT id, text, completed FROM todos;"
	items := []todos.Todo{}

	rows, err := s.db.Query(sql)
	if err != nil {
		log.Printf("SQLStore List: %v", err)
		return items
	}
	defer rows.Close()
	for rows.Next() {
		t := todos.Todo{}
		rows.Scan(&t.Id, &t.Title, &t.Completed)
		items = append(items, t)
	}
	return items
}

func (s *SqliteStore) Complete(id int, complete bool) error {
	sql := "UPDATE todos SET completed = ? WHERE id = ?;"
	stmt, err := s.db.Prepare(sql)
	if err != nil {
		return err
	}

	defer stmt.Close()
	_, err = stmt.Exec(complete, id)

	if err != nil {
		return err
	}
	return nil
}
