package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"todo/internal/apperrors"
	"todo/internal/model"
)

type mockService struct {
	todo *model.ResponseTodoDTO
	err  error
}

func (m *mockService) CreateTodo(ctx context.Context, todo *model.RequestTodoCreateDTO) (*model.ResponseTodoDTO, error) {
	if m.err != nil {
		return nil, m.err
	}

	return m.todo, nil
}

func (m *mockService) GetTodos(ctx context.Context) ([]*model.ResponseTodoDTO, error) {
	if m.err != nil {
		return nil, m.err
	}

	return []*model.ResponseTodoDTO{}, nil
}

func (m *mockService) GetTodo(ctx context.Context, id int) (*model.ResponseTodoDTO, error) {
	if m.err != nil {
		return nil, m.err
	}

	return m.todo, nil
}

func (m *mockService) UpdateTodo(ctx context.Context, id int, todo *model.RequestTodoUpdateDTO) (*model.ResponseTodoDTO, error) {
	if m.err != nil {
		return nil, m.err
	}

	return m.todo, nil
}

func (m *mockService) DeleteTodo(ctx context.Context, id int) error {
	if m.err != nil {
		return m.err
	}

	return m.err
}

func TestCreateTodo_Success(t *testing.T) {
	service := &mockService{todo: &model.ResponseTodoDTO{
		ID:          1,
		Title:       "title",
		Description: "description",
	}}
	handler := NewTodoHandler(service)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /todos/create", handler.CreateTodo)

	body := `{"title":"Task title","description":"Description"}`
	request := httptest.NewRequest(http.MethodPost, "/todos/create", strings.NewReader(body))
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)

	createdTodo := model.ResponseDataDTO[*model.ResponseTodoDTO]{
		Status:     http.StatusText(http.StatusCreated),
		StatusCode: http.StatusCreated,
		Data:       &model.ResponseTodoDTO{},
	}

	if err := json.NewDecoder(recorder.Body).Decode(&createdTodo); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if recorder.Code != http.StatusCreated {
		t.Fatalf("got %d, expected %d", recorder.Code, http.StatusCreated)
	}
	if createdTodo.Data.ID != 1 {
		t.Fatalf("got id %d, expected 1", createdTodo.Data.ID)
	}
}

func TestCreateTodo_BadRequest(t *testing.T) {
	service := &mockService{}
	handler := NewTodoHandler(service)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /todos/create", handler.CreateTodo)

	body := `{"title":"Ta","description":"De"}`
	request := httptest.NewRequest(http.MethodPost, "/todos/create", strings.NewReader(body))
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)

	createdTodo := model.ResponseDataDTO[*model.ResponseTodoDTO]{
		Status:     http.StatusText(http.StatusBadRequest),
		StatusCode: http.StatusBadRequest,
		Data:       &model.ResponseTodoDTO{},
	}

	if err := json.NewDecoder(recorder.Body).Decode(&createdTodo); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("got %d, expected %d", recorder.Code, http.StatusBadRequest)
	}
}

func TestGetTodos_Success(t *testing.T) {
	service := &mockService{}
	handler := NewTodoHandler(service)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /todos", handler.GetTodos)

	request := httptest.NewRequest(http.MethodGet, "/todos", nil)
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)

	todo := model.ResponseDataDTO[[]*model.ResponseTodoDTO]{
		Status:     http.StatusText(http.StatusOK),
		StatusCode: http.StatusOK,
		Data:       []*model.ResponseTodoDTO{},
	}
	if err := json.NewDecoder(recorder.Body).Decode(&todo); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if recorder.Code != http.StatusOK {
		t.Fatalf("got %d, expected %d", recorder.Code, http.StatusOK)
	}
}

func TestGetTodo_Success(t *testing.T) {
	service := &mockService{todo: &model.ResponseTodoDTO{
		ID:    1,
		Title: "Task title",
	}}
	handler := NewTodoHandler(service)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /todos/{id}", handler.GetTodo)

	request := httptest.NewRequest(http.MethodGet, "/todos/1", nil)
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("got %d, expected %d", recorder.Code, http.StatusOK)
	}

	todo := model.ResponseDataDTO[*model.ResponseTodoDTO]{
		Status:     http.StatusText(http.StatusOK),
		StatusCode: http.StatusOK,
		Data:       &model.ResponseTodoDTO{},
	}
	if err := json.NewDecoder(recorder.Body).Decode(&todo); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if todo.Data.ID != 1 {
		t.Fatalf("got id %d, expected 1", todo.Data.ID)
	}
}

func TestGetTodo_NotFound(t *testing.T) {
	service := &mockService{err: apperrors.ErrNotFound}
	handler := NewTodoHandler(service)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /todos/{id}", handler.GetTodo)

	request := httptest.NewRequest(http.MethodGet, "/todos/999", nil)
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("got %d, expected %d", recorder.Code, http.StatusNotFound)
	}
}

func TestGetTodo_BadRequest(t *testing.T) {
	service := &mockService{err: apperrors.ErrInvalidId}
	handler := NewTodoHandler(service)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /todos/{id}", handler.GetTodo)

	request := httptest.NewRequest(http.MethodGet, "/todos/invalid", nil)
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("got %d, expected %d", recorder.Code, http.StatusBadRequest)
	}
}

func TestUpdateTodo_Success(t *testing.T) {
	service := &mockService{todo: &model.ResponseTodoDTO{
		ID:    1,
		Title: "New title",
	}}
	handler := NewTodoHandler(service)

	mux := http.NewServeMux()
	mux.HandleFunc("PATCH /todos/{id}", handler.UpdateTodo)

	body := `{"title":"New title"}`
	request := httptest.NewRequest(http.MethodPatch, "/todos/1", strings.NewReader(body))
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("got %d, expected %d", recorder.Code, http.StatusOK)
	}

	todo := model.ResponseDataDTO[*model.ResponseTodoDTO]{
		Status:     http.StatusText(http.StatusOK),
		StatusCode: http.StatusOK,
		Data:       &model.ResponseTodoDTO{},
	}
	if err := json.NewDecoder(recorder.Body).Decode(&todo); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if todo.Data.ID != 1 {
		t.Fatalf("got id %d, expected 1", todo.Data.ID)
	}
	if todo.Data.Title != "New title" {
		t.Fatalf("got title '%s', expected 'New title'", todo.Data.Title)
	}
}

func TestUpdateTodo_BadRequest(t *testing.T) {
	service := &mockService{}
	handler := NewTodoHandler(service)

	mux := http.NewServeMux()
	mux.HandleFunc("PATCH /todos/{id}", handler.UpdateTodo)

	body := `{"title":"ti", "description":"de"}`
	request := httptest.NewRequest(http.MethodPatch, "/todos/1", strings.NewReader(body))
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("got %d, expected %d", recorder.Code, http.StatusBadRequest)
	}
}

func TestUpdateTodo_NotFound(t *testing.T) {
	service := &mockService{err: apperrors.ErrNotFound}
	handler := NewTodoHandler(service)

	mux := http.NewServeMux()
	mux.HandleFunc("PATCH /todos/{id}", handler.UpdateTodo)

	body := `{"title":"title", "description":"description"}`
	request := httptest.NewRequest(http.MethodPatch, "/todos/999", strings.NewReader(body))
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("got %d, expected %d", recorder.Code, http.StatusNotFound)
	}
}

func TestUpdateTodo_InvalidID(t *testing.T) {
	service := &mockService{err: apperrors.ErrInvalidId}
	handler := NewTodoHandler(service)

	mux := http.NewServeMux()
	mux.HandleFunc("PATCH /todos/{id}", handler.UpdateTodo)

	body := `{"title":"title", "description":"description"}`
	request := httptest.NewRequest(http.MethodPatch, "/todos/invalid", strings.NewReader(body))
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("got %d, expected %d", recorder.Code, http.StatusBadRequest)
	}
}

func TestDeleteTodo_Success(t *testing.T) {
	service := &mockService{}
	handler := NewTodoHandler(service)

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /todos/{id}", handler.DeleteTodo)

	request := httptest.NewRequest(http.MethodDelete, "/todos/1", nil)
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)

	deletedTodo := model.ResponseDataDTO[bool]{}

	if err := json.NewDecoder(recorder.Body).Decode(&deletedTodo); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !deletedTodo.Data {
		t.Fatalf("got response %v, expected true", deletedTodo.Data)
	}
}

func TestDeleteTodo_InvalidID(t *testing.T) {
	service := &mockService{}
	handler := NewTodoHandler(service)

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /todos/{id}", handler.DeleteTodo)

	request := httptest.NewRequest(http.MethodDelete, "/todos/invalid", nil)
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("got %d, expected %d", recorder.Code, http.StatusBadRequest)
	}
}

func TestDeleteTodo_NotFound(t *testing.T) {
	service := &mockService{err: apperrors.ErrNotFound}
	handler := NewTodoHandler(service)

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /todos/{id}", handler.DeleteTodo)

	request := httptest.NewRequest(http.MethodDelete, "/todos/999", nil)
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("got %d, expected %d", recorder.Code, http.StatusNotFound)
	}
}
