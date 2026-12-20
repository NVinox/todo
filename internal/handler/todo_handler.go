package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"todo/internal/apperrors"
	"todo/internal/httputil"
	"todo/internal/model"
	"todo/internal/validate"
)

type TodoService interface {
	CreateTodo(ctx context.Context, todo *model.RequestTodoCreateDTO) (*model.ResponseTodoDTO, error)
	GetTodos(ctx context.Context) ([]*model.ResponseTodoDTO, error)
	GetTodo(ctx context.Context, id int) (*model.ResponseTodoDTO, error)
	UpdateTodo(ctx context.Context, id int, todo *model.RequestTodoUpdateDTO) (*model.ResponseTodoDTO, error)
	DeleteTodo(ctx context.Context, id int) error
}

type TodoHandler struct {
	service TodoService
}

func NewTodoHandler(service TodoService) *TodoHandler {
	return &TodoHandler{service: service}
}

func (h *TodoHandler) CreateTodo(w http.ResponseWriter, r *http.Request) {
	var req model.RequestTodoCreateDTO

	json.NewDecoder(r.Body).Decode(&req)
	if err := validate.Validate.Struct(req); err != nil {
		statusText := http.StatusText(http.StatusBadRequest)
		errors := strings.Split(err.Error(), "\n")

		httputil.SendError(w, http.StatusBadRequest, statusText, errors)
		slog.Warn("Create Todo", statusText, errors)

		return
	}

	todo, err := h.service.CreateTodo(r.Context(), &req)
	if err != nil {
		statusText := http.StatusText(http.StatusInternalServerError)
		errors := []string{http.StatusText(http.StatusInternalServerError)}

		httputil.SendError(w, http.StatusInternalServerError, statusText, errors)
		slog.Error("Create Todo", statusText, errors)

		return
	}

	data := &model.ResponseDataDTO[*model.ResponseTodoDTO]{
		StatusCode: http.StatusCreated,
		Status:     http.StatusText(http.StatusCreated),
		Data:       todo,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(data)
}

func (h *TodoHandler) GetTodos(w http.ResponseWriter, r *http.Request) {
	todos, err := h.service.GetTodos(r.Context())
	if err != nil {
		statusText := http.StatusText(http.StatusInternalServerError)
		errors := []string{http.StatusText(http.StatusInternalServerError)}

		httputil.SendError(w, http.StatusInternalServerError, statusText, errors)
		slog.Error("Get Todos", statusText, errors)

		return
	}

	if todos == nil {
		todos = []*model.ResponseTodoDTO{}
	}

	data := &model.ResponseDataDTO[[]*model.ResponseTodoDTO]{
		StatusCode: http.StatusOK,
		Status:     http.StatusText(http.StatusOK),
		Data:       todos,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func (h *TodoHandler) GetTodo(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		statusText := http.StatusText(http.StatusBadRequest)
		errors := []string{apperrors.ErrInvalidId.Error()}

		httputil.SendError(w, http.StatusBadRequest, statusText, errors)
		slog.Warn("Get Todo", "id", id, statusText, errors)

		return
	}

	todo, err := h.service.GetTodo(r.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, apperrors.ErrNotFound):
			statusText := http.StatusText(http.StatusNotFound)
			errors := []string{apperrors.ErrNotFound.Error()}

			httputil.SendError(w, http.StatusNotFound, statusText, errors)
			slog.Warn("Get Todo", "id", id, statusText, errors)
		case errors.Is(err, apperrors.ErrInvalidId):
			statusText := http.StatusText(http.StatusBadRequest)
			errors := []string{apperrors.ErrInvalidId.Error()}

			httputil.SendError(w, http.StatusBadRequest, statusText, errors)
			slog.Warn("Get Todo", "id", id, statusText, errors)
		default:
			statusText := http.StatusText(http.StatusInternalServerError)
			errors := []string{http.StatusText(http.StatusInternalServerError)}

			httputil.SendError(w, http.StatusInternalServerError, statusText, errors)
			slog.Error("Get Todo", "id", id, statusText, errors)
		}
		return
	}

	data := &model.ResponseDataDTO[*model.ResponseTodoDTO]{
		StatusCode: http.StatusOK,
		Status:     http.StatusText(http.StatusOK),
		Data:       todo,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func (h *TodoHandler) UpdateTodo(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		statusText := http.StatusText(http.StatusBadRequest)
		errors := []string{apperrors.ErrInvalidId.Error()}

		httputil.SendError(w, http.StatusBadRequest, statusText, errors)
		slog.Warn("Update Todo", "id", id, statusText, errors)

		return
	}

	var todoReq model.RequestTodoUpdateDTO

	json.NewDecoder(r.Body).Decode(&todoReq)
	if err := validate.Validate.Struct(todoReq); err != nil {
		statusText := http.StatusText(http.StatusBadRequest)
		errors := strings.Split(err.Error(), "\n")

		httputil.SendError(w, http.StatusBadRequest, statusText, errors)
		slog.Warn("Update Todo", statusText, errors)

		return
	}

	todo, err := h.service.UpdateTodo(r.Context(), id, &todoReq)
	if err != nil {
		switch {
		case errors.Is(err, apperrors.ErrNotFound):
			statusText := http.StatusText(http.StatusNotFound)
			errors := []string{apperrors.ErrNotFound.Error()}

			httputil.SendError(w, http.StatusNotFound, statusText, errors)
			slog.Warn("Update Todo", "id", id, statusText, errors)
		case errors.Is(err, apperrors.ErrInvalidId):
			statusText := http.StatusText(http.StatusBadRequest)
			errors := []string{apperrors.ErrInvalidId.Error()}

			httputil.SendError(w, http.StatusBadRequest, statusText, errors)
			slog.Warn("Update Todo", "id", id, statusText, errors)
		case errors.Is(err, apperrors.ErrNothingUpdate):
			statusText := http.StatusText(http.StatusBadRequest)
			errors := []string{apperrors.ErrNothingUpdate.Error()}

			httputil.SendError(w, http.StatusBadRequest, statusText, errors)
			slog.Warn("Update Todo", statusText, errors)
		default:
			statusText := http.StatusText(http.StatusInternalServerError)
			errors := []string{http.StatusText(http.StatusInternalServerError)}

			httputil.SendError(w, http.StatusInternalServerError, statusText, errors)
			slog.Error("Update Todo", "id", id, statusText, errors)
		}
		return
	}

	data := &model.ResponseDataDTO[*model.ResponseTodoDTO]{
		StatusCode: http.StatusOK,
		Status:     http.StatusText(http.StatusOK),
		Data:       todo,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func (h *TodoHandler) DeleteTodo(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		statusText := http.StatusText(http.StatusBadRequest)
		errors := []string{apperrors.ErrInvalidId.Error()}

		httputil.SendError(w, http.StatusBadRequest, statusText, errors)
		slog.Warn("Delete Todo", "id", id, statusText, errors)

		return
	}

	err = h.service.DeleteTodo(r.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, apperrors.ErrNotFound):
			statusText := http.StatusText(http.StatusNotFound)
			errors := []string{apperrors.ErrNotFound.Error()}

			httputil.SendError(w, http.StatusNotFound, statusText, errors)
			slog.Warn("Delete Todo", "id", id, statusText, errors)
		case errors.Is(err, apperrors.ErrInvalidId):
			statusText := http.StatusText(http.StatusBadRequest)
			errors := []string{apperrors.ErrInvalidId.Error()}

			httputil.SendError(w, http.StatusBadRequest, statusText, errors)
			slog.Warn("Delete Todo", "id", id, statusText, errors)
		default:
			statusText := http.StatusText(http.StatusInternalServerError)
			errors := []string{http.StatusText(http.StatusInternalServerError)}

			httputil.SendError(w, http.StatusInternalServerError, statusText, errors)
			slog.Error("Delete Todo", "id", id, statusText, errors)
		}
		return
	}

	data := &model.ResponseDataDTO[bool]{
		StatusCode: http.StatusOK,
		Status:     http.StatusText(http.StatusOK),
		Data:       true,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}
