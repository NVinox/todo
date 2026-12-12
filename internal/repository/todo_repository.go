package repository

import (
	"context"
	"todo/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TodoRepository interface {
	CreateTodo(ctx context.Context, todo *model.Todo) (*model.Todo, error)
	GetTodos(ctx context.Context) ([]*model.Todo, error)
	GetTodo(ctx context.Context, id int) (*model.Todo, error)
	DeleteTodo(ctx context.Context, id int) error
}

type postgresTodoRepository struct {
	db *pgxpool.Pool
}

func NewTodoRepository(db *pgxpool.Pool) TodoRepository {
	return &postgresTodoRepository{db: db}
}

func (r *postgresTodoRepository) CreateTodo(ctx context.Context, todo *model.Todo) (*model.Todo, error) {
	sql := `INSERT INTO todos (title, description)
					VALUES ($1, $2)
					RETURNING id, is_completed, created_at, updated_at`
	var todoResponse model.Todo

	err := r.db.QueryRow(ctx, sql, todo.Title, todo.Description).Scan(&todoResponse.ID, &todoResponse.IsCompleted, &todoResponse.CreatedAt, &todoResponse.UpdatedAt)
	if err != nil {
		return nil, err
	}

	todoResponse.Title = todo.Title
	todoResponse.Description = todo.Description

	return &todoResponse, err
}

func (r *postgresTodoRepository) GetTodos(ctx context.Context) ([]*model.Todo, error) {
	query := `SELECT * FROM todos ORDER BY created_at DESC;`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var todos []*model.Todo

	for rows.Next() {
		var todo model.Todo

		if err := rows.Scan(&todo.ID, &todo.Title, &todo.Description, &todo.IsCompleted, &todo.CreatedAt, &todo.UpdatedAt); err != nil {
			return nil, err
		}

		todos = append(todos, &todo)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return todos, nil
}

func (r *postgresTodoRepository) GetTodo(ctx context.Context, id int) (*model.Todo, error) {
	sql := `SELECT * FROM todos WHERE id = $1`
	var todo model.Todo

	err := r.db.QueryRow(ctx, sql, id).Scan(&todo.ID, &todo.Title, &todo.Description, &todo.IsCompleted, &todo.CreatedAt, &todo.UpdatedAt)

	return &todo, err
}

func (r *postgresTodoRepository) DeleteTodo(ctx context.Context, id int) error {
	sql := `DELETE FROM todos WHERE id = $1`
	tag, err := r.db.Exec(ctx, sql, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}
