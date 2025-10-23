package main

import (
	"github.com/bchirgwin/todo-app/internal/config"
	"github.com/bchirgwin/todo-app/internal/server"
)

func main() {
	cfg, err := config.LoadConfig(".env")
	if err != nil {
		panic(err)
	}
	svr, err := server.NewServer(cfg)
	if err != nil {
		panic(err)
	}
	svr.Start()
}
