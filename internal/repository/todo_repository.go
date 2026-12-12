package repository

import (
	"context"
	"todo/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TodoRepository interface {
	GetTodos(ctx context.Context) ([]*model.Todo, error)
}

type postgresTodoRepository struct {
	db *pgxpool.Pool
}

func NewTodoRepository(db *pgxpool.Pool) TodoRepository {
	return &postgresTodoRepository{db: db}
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
