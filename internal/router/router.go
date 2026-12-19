package router

import (
	"net/http"
	"todo/internal/handler"
	"todo/internal/repository"
	"todo/internal/service"

	"github.com/jackc/pgx/v5/pgxpool"
)

func New(pool *pgxpool.Pool) http.Handler {
	todoRepository := repository.NewTodoRepository(pool)
	todoService := service.NewTodoService(todoRepository)
	todoHandler := handler.NewTodoHandler(todoService)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /todos/create", todoHandler.CreateTodo)
	mux.HandleFunc("GET /todos", todoHandler.GetTodos)
	mux.HandleFunc("GET /todos/{id}", todoHandler.GetTodo)
	mux.HandleFunc("PATCH /todos/{id}", todoHandler.UpdateTodo)
	mux.HandleFunc("DELETE /todos/{id}", todoHandler.DeleteTodo)

	healthHandler := handler.NewHealthHandler()

	mux.HandleFunc("GET /health", healthHandler.Health)

	return mux
}
