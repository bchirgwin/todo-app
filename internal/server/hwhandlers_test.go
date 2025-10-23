package server_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bchirgwin/todo-app/internal/server"
)

func TestHwRoute(t *testing.T) {
	req := httptest.NewRequest("GET", "/hw", nil)
	rr := httptest.NewRecorder()

	server.HandleHelloWorld(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}


	want := "Hello World"
	if rr.Body.String() != want {
		t.Errorf("handler returned unexpected body: got %v want %v", rr.Body.String(), want)
	}
}

func TestHwpageRoute(t *testing.T) {
	req := httptest.NewRequest("GET", "/hwpage", nil)
	rr := httptest.NewRecorder()

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	server.HandleHelloWorldPage(rr, req)

	got := rr.Body.String()
	want := "<p>Hello World!</p>"
	if !strings.Contains(got, want) {
		t.Fatalf("handler returned unexpected body: got %v want %v", got, want)
	}
}
