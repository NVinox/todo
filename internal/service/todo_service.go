package service

import (
	"context"
	"todo/internal/model"
	"todo/internal/repository"
)

type TodoService struct {
	repository repository.TodoRepository
}

func NewTodoService(repository repository.TodoRepository) *TodoService {
	return &TodoService{repository: repository}
}

func (s *TodoService) CreateTodo(ctx context.Context, title, description string) (*model.Todo, error) {
	todo := model.Todo{
		Title:       title,
		Description: description,
	}
	return s.repository.CreateTodo(ctx, &todo)
}

func (s *TodoService) GetTodos(ctx context.Context) ([]*model.Todo, error) {
	return s.repository.GetTodos(ctx)
}

func (s *TodoService) GetTodo(ctx context.Context, id int) (*model.Todo, error) {
	return s.repository.GetTodo(ctx, id)
}

func (s *TodoService) UpdateTodo(ctx context.Context, id int, todo *model.TodoUpdateRequest) (*model.Todo, error) {
	return s.repository.UpdateTodo(ctx, id, todo)
}

func (s *TodoService) DeleteTodo(ctx context.Context, id int) error {
	return s.repository.DeleteTodo(ctx, id)
}
