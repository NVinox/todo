package service

import (
	"context"
	"errors"
	"testing"
	"todo/internal/apperrors"
	"todo/internal/model"

	"github.com/jackc/pgx/v5"
)

type mockRepo struct {
	todos  []*model.Todo
	err    error
	called bool
}

func (m *mockRepo) CreateTodo(ctx context.Context, todo *model.TodoCreateRequest) (*model.Todo, error) {
	return nil, m.err
}

func (m *mockRepo) GetTodos(ctx context.Context) ([]*model.Todo, error) {
	return nil, m.err
}

func (m *mockRepo) GetTodo(ctx context.Context, id int) (*model.Todo, error) {
	return nil, m.err
}

func (m *mockRepo) UpdateTodo(ctx context.Context, id int, todo *model.TodoUpdateRequest) (*model.Todo, error) {
	return nil, m.err
}

func (m *mockRepo) DeleteTodo(ctx context.Context, id int) error {
	return m.err
}

func TestGetTodo(t *testing.T) {
	repo := &mockRepo{}
	service := NewTodoService(repo)

	_, err := service.GetTodo(context.Background(), 1)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestGetTodo_InvalidID(t *testing.T) {
	repo := &mockRepo{called: false}
	service := NewTodoService(repo)

	_, err := service.GetTodo(context.Background(), -1)

	if !errors.Is(err, apperrors.ErrInvalidId) {
		t.Errorf("expected ErrInvalidID, got %v", err)
	}
	if repo.called {
		t.Error("repository should not be called for invalid ID")
	}
}

func TestGetTodo_NotFound(t *testing.T) {
	mock := &mockRepo{err: pgx.ErrNoRows}
	svc := NewTodoService(mock)

	_, err := svc.GetTodo(context.Background(), 1)

	if !errors.Is(err, apperrors.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}
