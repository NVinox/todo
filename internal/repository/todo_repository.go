package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"todo/internal/apperrors"
	"todo/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type postgresTodoRepository struct {
	db *pgxpool.Pool
}

func NewTodoRepository(db *pgxpool.Pool) *postgresTodoRepository {
	return &postgresTodoRepository{db: db}
}

func (r *postgresTodoRepository) CreateTodo(ctx context.Context, todo *model.RequestTodoCreateDTO) (*model.ResponseTodoDTO, error) {
	sql := `INSERT INTO todos (title, description)
					VALUES ($1, $2)
					RETURNING id, title, description, is_completed, created_at, updated_at`
	var todoResponse model.ResponseTodoDTO

	err := r.db.QueryRow(ctx, sql, todo.Title, todo.Description).Scan(
		&todoResponse.ID,
		&todoResponse.Title,
		&todoResponse.Description,
		&todoResponse.IsCompleted,
		&todoResponse.CreatedAt,
		&todoResponse.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return &todoResponse, err
}

func (r *postgresTodoRepository) GetTodos(ctx context.Context) ([]*model.ResponseTodoDTO, error) {
	query := `SELECT * FROM todos ORDER BY created_at DESC;`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var todos []*model.ResponseTodoDTO

	for rows.Next() {
		var todo model.ResponseTodoDTO

		if err := rows.Scan(
			&todo.ID,
			&todo.Title,
			&todo.Description,
			&todo.IsCompleted,
			&todo.CreatedAt,
			&todo.UpdatedAt); err != nil {
			return nil, err
		}

		todos = append(todos, &todo)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return todos, nil
}

func (r *postgresTodoRepository) GetTodo(ctx context.Context, id int) (*model.ResponseTodoDTO, error) {
	sql := `SELECT * FROM todos WHERE id = $1`
	var todo model.ResponseTodoDTO

	err := r.db.QueryRow(ctx, sql, id).Scan(
		&todo.ID,
		&todo.Title,
		&todo.Description,
		&todo.IsCompleted,
		&todo.CreatedAt,
		&todo.UpdatedAt)

	if err != nil {
		return nil, apperrors.ErrNotFound
	}

	return &todo, nil
}

func (r *postgresTodoRepository) UpdateTodo(ctx context.Context, id int, todo *model.RequestTodoUpdateDTO) (*model.ResponseTodoDTO, error) {
	setParts := []string{}
	args := []any{}
	argIdx := 1

	if todo.Title != nil {
		setParts = append(setParts, fmt.Sprintf("title = $%d", argIdx))
		args = append(args, *todo.Title)
		argIdx++
	}

	if todo.Description != nil {
		setParts = append(setParts, fmt.Sprintf("description = $%d", argIdx))
		args = append(args, *todo.Description)
		argIdx++
	}

	if todo.IsCompleted != nil {
		setParts = append(setParts, fmt.Sprintf("is_completed = $%d", argIdx))
		args = append(args, *todo.IsCompleted)
		argIdx++
	}

	if len(setParts) == 0 {
		return nil, apperrors.ErrNothingUpdate
	}

	args = append(args, id)
	sql := fmt.Sprintf(
		`UPDATE todos SET %s WHERE id = $%d 
		RETURNING id, title, description, is_completed, created_at, updated_at`,
		strings.Join(setParts, ", "),
		argIdx)

	var todoResponse model.ResponseTodoDTO

	if err := r.db.QueryRow(ctx, sql, args...).Scan(
		&todoResponse.ID,
		&todoResponse.Title,
		&todoResponse.Description,
		&todoResponse.IsCompleted,
		&todoResponse.CreatedAt,
		&todoResponse.UpdatedAt); err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			return nil, apperrors.ErrNotFound
		}

		return nil, err
	}

	return &todoResponse, nil
}

func (r *postgresTodoRepository) DeleteTodo(ctx context.Context, id int) error {
	sql := `DELETE FROM todos WHERE id = $1`
	tag, err := r.db.Exec(ctx, sql, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return apperrors.ErrNotFound
	}

	return nil
}
