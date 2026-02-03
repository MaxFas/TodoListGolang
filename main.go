package main

import (
	"todo/http"
	"todo/todo"
)

func main() {
	todolist := todo.NewList()
	httpHandlers := http.NewHTTPHandlers(todolist)
	server := http.NewHTTPServer(httpHandlers)

	server.StartServer()
}
