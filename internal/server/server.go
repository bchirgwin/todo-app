package server

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/bchirgwin/todo-app/internal/config"
	"github.com/bchirgwin/todo-app/internal/storage"
	"github.com/bchirgwin/todo-app/internal/todos"
)

type Server struct {
	server     *http.Server
	TodoStore  storage.TodoStore
	storeClose func()
}

// corsMiddleware sets the necessary CORS headers
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Set the Access-Control-Allow-Origin header to allow requests from any origin.
		// For production, consider replacing "*" with specific allowed origins.
		w.Header().Set("Access-Control-Allow-Origin", "*")

		// Set the Access-Control-Allow-Methods header to specify allowed HTTP methods.
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")

		// Set the Access-Control-Allow-Headers header to specify allowed request headers.
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		// Handle preflight (OPTIONS) requests
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		// Call the next handler in the chain
		next.ServeHTTP(w, r)
	})
}

// TimingMiddleware wraps an http.Handler and logs the request duration.
func TimingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		startTime := time.Now()
		next.ServeHTTP(w, r) // Call the next handler in the chain
		duration := time.Since(startTime)
		log.Printf("Request: %s %s took %s", r.Method, r.URL.Path, duration)
	})
}

func addTodos(store storage.TodoStore) {
	_, err := store.Save(todos.NewTodo("Learn Go"))
	if err != nil {
		log.Printf("Unable to save todo during reset: %v", err)
	}
	_, err = store.Save(todos.NewTodo("Learn templ"))
	if err != nil {
		log.Printf("Unable to save todo during reset: %v", err)
	}
	_, err = store.Save(todos.NewTodo("Learn htmx"))
	if err != nil {
		log.Printf("Unable to save todo during reset: %v", err)
	}
	_, err = store.Save(todos.NewTodo("Learn alpinejs"))
	if err != nil {
		log.Printf("Unable to save todo during reset: %v", err)
	}
	_, err = store.Save(todos.NewTodo("This is a very long to do that has nothing todo but test a long to wraps"))
	if err != nil {
		log.Printf("Unable to save todo during reset: %v", err)
	}

	err = store.Complete(2, true)
	if err != nil {
		log.Printf("Unable to mark todo completed during reset: %v", err)
	}
}

// RegisterRoutes creates a new mux and adds route handlers
func (s *Server) RegisterRoutes() http.Handler {
	mux := http.NewServeMux()

	// serve files in public
	mux.Handle("GET /public/", http.StripPrefix("/public/", http.FileServer(http.Dir("public"))))

	mux.HandleFunc( "GET /hw", HandleHelloWorld)
	mux.HandleFunc("GET /hwpage", HandleHelloWorldPage)

	mux.HandleFunc("GET /", s.HandleHome)

	mux.HandleFunc("GET /todos", s.HandleHome)

	mux.HandleFunc("POST /todos", s.HandleAddTodo)

	mux.HandleFunc("POST /todos/{id}/completed", s.HandleToggleCompleted)

	mux.HandleFunc("DELETE /todos/{id}", s.HandleDeleteTodo)

	// Apply Timing & CORS middleware
	handler := TimingMiddleware(corsMiddleware(mux))
	return handler
}

func NewServer(cfg config.Config) (*Server, error) {

	svr := Server{}

	if cfg.DbReset == "1" {
		storage.ResetDb(cfg.Filename)
	}

	switch cfg.Store {
	case "sqlite":
		svr.TodoStore, svr.storeClose = storage.NewSqliteStore(cfg.Filename)
	case "slice":
		svr.TodoStore, svr.storeClose = storage.NewSliceStore(cfg.Filename)
	case "map":
		svr.TodoStore, svr.storeClose = storage.NewMapStore(cfg.Filename)
	}

	if cfg.DbReset == "1" {
		addTodos(svr.TodoStore)
	}

	svr.server = &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Port),
		Handler:      svr.RegisterRoutes(),
		IdleTimeout:  time.Minute,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	return &svr, nil
}

func (s *Server) Start() {

	go func() {
		fmt.Printf("Listening on %s\n", s.server.Addr)
		if err := s.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Unable to start server: %v", err)
		}
	}()

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt)
	<-shutdown
	log.Println("Shutting down server...")
	defer s.storeClose()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := s.server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
	log.Println("Server shutdown complete")
}

func (s *Server) Stop() error {
	s.storeClose()
	return s.server.Shutdown(context.Background())
}
