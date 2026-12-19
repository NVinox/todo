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
	todo              *model.ResponseTodoDTO
	err               error
	called            bool
	todoCreateRequest *model.RequestTodoCreateDTO
	todoUpdateRequest *model.RequestTodoUpdateDTO
}

func (m *mockRepo) CreateTodo(ctx context.Context, todo *model.RequestTodoCreateDTO) (*model.ResponseTodoDTO, error) {
	m.called = true
	m.todoCreateRequest = todo

	if m.err != nil {
		return nil, m.err
	}

	return m.todo, nil
}

func (m *mockRepo) GetTodos(ctx context.Context) ([]*model.ResponseTodoDTO, error) {
	m.called = true

	if m.err != nil {
		return nil, m.err
	}

	return []*model.ResponseTodoDTO{}, nil
}

func (m *mockRepo) GetTodo(ctx context.Context, id int) (*model.ResponseTodoDTO, error) {
	m.called = true

	if m.err != nil {
		return nil, m.err
	}

	return m.todo, nil
}

func (m *mockRepo) UpdateTodo(ctx context.Context, id int, todo *model.RequestTodoUpdateDTO) (*model.ResponseTodoDTO, error) {
	m.called = true
	m.todoUpdateRequest = todo

	if m.err != nil {
		return nil, m.err
	}

	return &model.ResponseTodoDTO{}, nil
}

func (m *mockRepo) DeleteTodo(ctx context.Context, id int) error {
	m.called = true

	if m.err != nil {
		return m.err
	}

	return nil
}

func TestCreateTodo_Success(t *testing.T) {
	expected := &model.ResponseTodoDTO{
		ID:          1,
		Title:       "Title",
		Description: "Description",
	}
	mock := &mockRepo{todo: expected}
	service := NewTodoService(mock)
	req := &model.RequestTodoCreateDTO{
		Title:       "Title",
		Description: "Description",
	}

	got, err := service.CreateTodo(context.Background(), req)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got == nil {
		t.Fatalf("expected todo but got nil: %v", err)
	}

	if got.ID != expected.ID || got.Title != expected.Title {
		t.Errorf("got %+v, expected %+v", got, expected)
	}

	if !mock.called {
		t.Error("expected repository was called")
	}

	if mock.todoCreateRequest.Title != req.Title {
		t.Errorf("repository got title %s, expected %s", mock.todoCreateRequest.Title, req.Title)
	}
}

func TestCreateTodo_RepoError(t *testing.T) {
	repoErr := errors.New("db connection lost")
	repo := &mockRepo{err: repoErr}
	svc := NewTodoService(repo)

	_, err := svc.CreateTodo(context.Background(), &model.RequestTodoCreateDTO{
		Title: "Test",
	})

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, repoErr) {
		t.Errorf("got error %v, expected %v", err, repoErr)
	}
}

func TestGetTodos_Success(t *testing.T) {
	mockRepo := &mockRepo{}
	service := NewTodoService(mockRepo)

	_, err := service.GetTodos(context.Background())

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestGetTodos_RepoError(t *testing.T) {
	repoErr := errors.New("db connection lost")
	repo := &mockRepo{err: repoErr}
	svc := NewTodoService(repo)

	_, err := svc.GetTodos(context.Background())

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, repoErr) {
		t.Errorf("got error %v, expected %v", err, repoErr)
	}
}

func TestGetTodo_Success(t *testing.T) {
	expected := &model.ResponseTodoDTO{ID: 1, Title: "test"}
	mock := &mockRepo{todo: expected}
	svc := NewTodoService(mock)

	todo, err := svc.GetTodo(context.Background(), 1)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if todo.ID != expected.ID || todo.Title != expected.Title {
		t.Errorf("got %+v, want %+v", todo, expected)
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

func TestGetTodo_UnknownError(t *testing.T) {
	mock := &mockRepo{err: errors.New("db down")}
	svc := NewTodoService(mock)

	_, err := svc.GetTodo(context.Background(), 1)

	if err == nil {
		t.Error("expected error, got nil")
	}

	if errors.Is(err, apperrors.ErrNotFound) || errors.Is(err, apperrors.ErrInvalidId) {
		t.Errorf("error should be internal, got %v", err)
	}
}

func TestDeleteTodo_Success(t *testing.T) {
	repo := &mockRepo{}
	service := NewTodoService(repo)

	err := service.DeleteTodo(context.Background(), 1)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if errors.Is(err, apperrors.ErrNotFound) || errors.Is(err, apperrors.ErrInvalidId) {
		t.Errorf("error should be internal, got %v", err)
	}
}

func TestDeleteTodo_InvalidId(t *testing.T) {
	repo := &mockRepo{}
	service := NewTodoService(repo)

	err := service.DeleteTodo(context.Background(), 0)

	if err == nil {
		t.Error("expected error, got nil")
	}

	if !errors.Is(err, apperrors.ErrInvalidId) {
		t.Errorf("expected ErrInvalidID, got %v", err)
	}

	if repo.called {
		t.Error("repository should not be called for invalid ID")
	}
}

func TestUpdateTodo_Success(t *testing.T) {
	expected := &model.ResponseTodoDTO{
		Title: "Title",
	}
	repo := &mockRepo{todo: expected}
	service := NewTodoService(repo)
	request := &model.RequestTodoUpdateDTO{
		Title: new("Title"),
	}

	todo, err := service.UpdateTodo(context.Background(), 1, request)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if errors.Is(err, apperrors.ErrNotFound) || errors.Is(err, apperrors.ErrInvalidId) {
		t.Errorf("error should be internal, got %v", err)
	}

	if repo.todo.Title != expected.Title {
		t.Errorf("got %+v, want %+v", todo, expected)
	}
}

func TestUpdateTodo_NothingToUpdate(t *testing.T) {
	repo := &mockRepo{}
	svc := NewTodoService(repo)

	_, err := svc.UpdateTodo(context.Background(), 1, &model.RequestTodoUpdateDTO{})

	if !errors.Is(err, apperrors.ErrNothingUpdate) {
		t.Errorf("expected ErrNothingUpdate, got %v", err)
	}
	if repo.called {
		t.Error("expected repository was called")
	}
}

func TestUpdateTodo_InvalidId(t *testing.T) {
	repo := &mockRepo{}
	service := NewTodoService(repo)

	_, err := service.UpdateTodo(context.Background(), 0, &model.RequestTodoUpdateDTO{})

	if err == nil {
		t.Error("expected error, got nil")
	}

	if !errors.Is(err, apperrors.ErrInvalidId) {
		t.Errorf("expected ErrInvalidID, got %v", err)
	}

	if repo.called {
		t.Error("repository should not be called for invalid ID")
	}
}
