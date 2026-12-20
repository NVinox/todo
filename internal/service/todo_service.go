package service

import (
	"context"
	"errors"
	"fmt"
	"todo/internal/apperrors"
	"todo/internal/model"

	"github.com/jackc/pgx/v5"
)

type TodoRepository interface {
	CreateTodo(ctx context.Context, todo *model.RequestTodoCreateDTO) (*model.ResponseTodoDTO, error)
	GetTodos(ctx context.Context) ([]*model.ResponseTodoDTO, error)
	GetTodo(ctx context.Context, id int) (*model.ResponseTodoDTO, error)
	UpdateTodo(ctx context.Context, id int, todo *model.RequestTodoUpdateDTO) (*model.ResponseTodoDTO, error)
	DeleteTodo(ctx context.Context, id int) error
}

type TodoService struct {
	repository TodoRepository
}

func NewTodoService(repository TodoRepository) *TodoService {
	return &TodoService{repository: repository}
}

func (s *TodoService) CreateTodo(ctx context.Context, todo *model.RequestTodoCreateDTO) (*model.ResponseTodoDTO, error) {
	return s.repository.CreateTodo(ctx, todo)
}

func (s *TodoService) GetTodos(ctx context.Context) ([]*model.ResponseTodoDTO, error) {
	return s.repository.GetTodos(ctx)
}

func (s *TodoService) GetTodo(ctx context.Context, id int) (*model.ResponseTodoDTO, error) {
	if id <= 0 {
		return nil, apperrors.ErrInvalidId
	}

	todo, err := s.repository.GetTodo(ctx, id)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.ErrNotFound
		}

		return nil, fmt.Errorf("service.GetTodo: %w", err)
	}

	return todo, nil
}

func (s *TodoService) UpdateTodo(ctx context.Context, id int, todo *model.RequestTodoUpdateDTO) (*model.ResponseTodoDTO, error) {
	if id <= 0 {
		return nil, apperrors.ErrInvalidId
	}

	if todo.Title == nil && todo.Description == nil && todo.IsCompleted == nil {
		return nil, apperrors.ErrNothingUpdate
	}

	return s.repository.UpdateTodo(ctx, id, todo)
}

func (s *TodoService) DeleteTodo(ctx context.Context, id int) error {
	if id <= 0 {
		return apperrors.ErrInvalidId
	}

	err := s.repository.DeleteTodo(ctx, id)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return apperrors.ErrNotFound
		}

		return fmt.Errorf("service.DeleteTodo: %w", err)
	}

	return nil
}
