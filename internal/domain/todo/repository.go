package todo

import (
	"context"
	"errors"
)

var ErrNotFound = errors.New("todo not found")

// Repository describes storage operations for todo entity.
type Repository interface {
	Create(ctx context.Context, t Todo) (Todo, error)
	GetByID(ctx context.Context, id string) (Todo, error)
	List(ctx context.Context) ([]Todo, error)
	Update(ctx context.Context, t Todo) (Todo, error)
	Delete(ctx context.Context, id string) error
}
