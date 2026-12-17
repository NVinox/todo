package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"todo/internal/apperrors"
	"todo/internal/httputil"
	"todo/internal/model"
	"todo/internal/service"
	"todo/internal/validate"
)

type TodoHandler struct {
	service *service.TodoService
}

func NewTodoHandler(service *service.TodoService) *TodoHandler {
	return &TodoHandler{service: service}
}

func (h *TodoHandler) CreateTodo(w http.ResponseWriter, r *http.Request) {
	var req model.TodoCreateRequest

	json.NewDecoder(r.Body).Decode(&req)
	if err := validate.Validate.Struct(req); err != nil {
		httputil.SendError(w, http.StatusBadRequest,
			http.StatusText(http.StatusBadRequest),
			strings.Split(err.Error(), "\n"))
		return
	}

	todo, err := h.service.CreateTodo(r.Context(), &req)
	if err != nil {
		httputil.SendError(w, http.StatusInternalServerError,
			http.StatusText(http.StatusInternalServerError),
			[]string{http.StatusText(http.StatusInternalServerError)})
		return
	}

	data := &model.Data[*model.Todo]{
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
		httputil.SendError(w, http.StatusInternalServerError,
			http.StatusText(http.StatusInternalServerError),
			[]string{http.StatusText(http.StatusInternalServerError)})
		return
	}

	if todos == nil {
		todos = []*model.Todo{}
	}

	data := &model.Data[[]*model.Todo]{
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
		httputil.SendError(w, http.StatusBadRequest,
			http.StatusText(http.StatusBadRequest),
			[]string{apperrors.ErrInvalidId.Error()})
		return
	}

	todo, err := h.service.GetTodo(r.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, apperrors.ErrNotFound):
			httputil.SendError(w, http.StatusNotFound,
				http.StatusText(http.StatusNotFound),
				[]string{apperrors.ErrNotFound.Error()})
		case errors.Is(err, apperrors.ErrInvalidId):
			httputil.SendError(w, http.StatusBadRequest,
				http.StatusText(http.StatusBadRequest),
				[]string{apperrors.ErrInvalidId.Error()})
		default:
			httputil.SendError(w, http.StatusInternalServerError,
				http.StatusText(http.StatusInternalServerError),
				[]string{http.StatusText(http.StatusInternalServerError)})
		}
		return
	}

	data := &model.Data[*model.Todo]{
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
		httputil.SendError(w, http.StatusBadRequest,
			http.StatusText(http.StatusBadRequest),
			[]string{apperrors.ErrInvalidId.Error()})
		return
	}

	var todoReq model.TodoUpdateRequest

	json.NewDecoder(r.Body).Decode(&todoReq)
	if err := validate.Validate.Struct(todoReq); err != nil {
		httputil.SendError(w, http.StatusBadRequest,
			http.StatusText(http.StatusBadRequest),
			strings.Split(err.Error(), "\n"))
		return
	}

	todo, err := h.service.UpdateTodo(r.Context(), id, &todoReq)
	if err != nil {
		switch {
		case errors.Is(err, apperrors.ErrNotFound):
			httputil.SendError(w, http.StatusNotFound,
				http.StatusText(http.StatusNotFound),
				[]string{apperrors.ErrNotFound.Error()})
		case errors.Is(err, apperrors.ErrInvalidId):
			httputil.SendError(w, http.StatusBadRequest,
				http.StatusText(http.StatusBadRequest),
				[]string{apperrors.ErrInvalidId.Error()})
		case errors.Is(err, apperrors.ErrNothingUpdate):
			httputil.SendError(w, http.StatusBadRequest,
				http.StatusText(http.StatusBadRequest),
				[]string{apperrors.ErrNothingUpdate.Error()})
		default:
			httputil.SendError(w, http.StatusInternalServerError,
				http.StatusText(http.StatusInternalServerError),
				[]string{http.StatusText(http.StatusInternalServerError)})
		}
		return
	}

	data := &model.Data[*model.Todo]{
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
		httputil.SendError(w, http.StatusBadRequest,
			http.StatusText(http.StatusBadRequest),
			[]string{apperrors.ErrInvalidId.Error()})
		return
	}

	err = h.service.DeleteTodo(r.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, apperrors.ErrNotFound):
			httputil.SendError(w, http.StatusNotFound,
				http.StatusText(http.StatusNotFound),
				[]string{apperrors.ErrNotFound.Error()})
		case errors.Is(err, apperrors.ErrInvalidId):
			httputil.SendError(w, http.StatusBadRequest,
				http.StatusText(http.StatusBadRequest),
				[]string{apperrors.ErrInvalidId.Error()})
		default:
			httputil.SendError(w, http.StatusInternalServerError,
				http.StatusText(http.StatusInternalServerError),
				[]string{http.StatusText(http.StatusInternalServerError)})
		}
		return
	}

	data := &model.Data[bool]{
		StatusCode: http.StatusOK,
		Status:     http.StatusText(http.StatusOK),
		Data:       true,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}
