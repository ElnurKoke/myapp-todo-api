package postgres

import (
	"context"
	"database/sql"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	domaintodo "todo/internal/domain/todo"
)

type TodoRepository struct {
	pool *pgxpool.Pool
}

func NewTodoRepository(pool *pgxpool.Pool) *TodoRepository {
	return &TodoRepository{pool: pool}
}

func (r *TodoRepository) Create(ctx context.Context, t domaintodo.Todo) (domaintodo.Todo, error) {
	const query = `
		INSERT INTO todos (user_id, title, description, status, created_at, updated_at, completed_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, user_id, title, description, status, created_at, updated_at, completed_at
	`

	var rowID int64
	var completedAt sql.NullTime
	err := r.pool.QueryRow(
		ctx,
		query,
		t.UserID,
		t.Title,
		t.Description,
		string(t.Status),
		t.CreatedAt,
		t.UpdatedAt,
		t.CompletedAt,
	).Scan(
		&rowID,
		&t.UserID,
		&t.Title,
		&t.Description,
		&t.Status,
		&t.CreatedAt,
		&t.UpdatedAt,
		&completedAt,
	)
	if err != nil {
		return domaintodo.Todo{}, err
	}

	t.ID = strconv.FormatInt(rowID, 10)
	t.CompletedAt = nullTimeToPtr(completedAt)
	return t, nil
}

func (r *TodoRepository) GetByID(ctx context.Context, id string) (domaintodo.Todo, error) {
	const query = `
		SELECT id, title, description, status, created_at, updated_at, completed_at
		FROM todos
		WHERE id = $1
	`

	rowID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return domaintodo.Todo{}, domaintodo.ErrNotFound
	}

	var t domaintodo.Todo
	var completedAt sql.NullTime
	err = r.pool.QueryRow(ctx, query, rowID).Scan(
		&rowID,
		&t.Title,
		&t.Description,
		&t.Status,
		&t.CreatedAt,
		&t.UpdatedAt,
		&completedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return domaintodo.Todo{}, domaintodo.ErrNotFound
		}
		return domaintodo.Todo{}, err
	}

	t.ID = strconv.FormatInt(rowID, 10)
	t.CompletedAt = nullTimeToPtr(completedAt)
	return t, nil
}

func (r *TodoRepository) List(ctx context.Context) ([]domaintodo.Todo, error) {
	const query = `
		SELECT id, title, description, status, created_at, updated_at, completed_at
		FROM todos
		ORDER BY id DESC
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domaintodo.Todo, 0)
	for rows.Next() {
		var rowID int64
		var t domaintodo.Todo
		var completedAt sql.NullTime
		if err := rows.Scan(
			&rowID,
			&t.Title,
			&t.Description,
			&t.Status,
			&t.CreatedAt,
			&t.UpdatedAt,
			&completedAt,
		); err != nil {
			return nil, err
		}

		t.ID = strconv.FormatInt(rowID, 10)
		t.CompletedAt = nullTimeToPtr(completedAt)
		items = append(items, t)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *TodoRepository) Update(ctx context.Context, t domaintodo.Todo) (domaintodo.Todo, error) {
	const query = `
		UPDATE todos
		SET title = $2,
		    description = $3,
		    status = $4,
		    updated_at = $5,
		    completed_at = $6
		WHERE id = $1
		RETURNING id, title, description, status, created_at, updated_at, completed_at
	`

	rowID, err := strconv.ParseInt(t.ID, 10, 64)
	if err != nil {
		return domaintodo.Todo{}, domaintodo.ErrNotFound
	}

	var completedAt sql.NullTime
	err = r.pool.QueryRow(
		ctx,
		query,
		rowID,
		t.Title,
		t.Description,
		string(t.Status),
		t.UpdatedAt,
		t.CompletedAt,
	).Scan(
		&rowID,
		&t.Title,
		&t.Description,
		&t.Status,
		&t.CreatedAt,
		&t.UpdatedAt,
		&completedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return domaintodo.Todo{}, domaintodo.ErrNotFound
		}
		return domaintodo.Todo{}, err
	}

	t.ID = strconv.FormatInt(rowID, 10)
	t.CompletedAt = nullTimeToPtr(completedAt)
	return t, nil
}

func (r *TodoRepository) Delete(ctx context.Context, id string) error {
	const query = `DELETE FROM todos WHERE id = $1`

	rowID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return domaintodo.ErrNotFound
	}

	tag, err := r.pool.Exec(ctx, query, rowID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domaintodo.ErrNotFound
	}
	return nil
}

func nullTimeToPtr(v sql.NullTime) *time.Time {
	if !v.Valid {
		return nil
	}
	t := v.Time
	return &t
}
