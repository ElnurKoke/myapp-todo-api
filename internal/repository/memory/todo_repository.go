package memory

import (
	"context"
	"strconv"
	"sync"
	"sync/atomic"

	domaintodo "todo/internal/domain/todo"
)

type TodoRepository struct {
	mu    sync.RWMutex
	seq   atomic.Uint64
	items map[string]domaintodo.Todo
}

func NewTodoRepository() *TodoRepository {
	return &TodoRepository{items: make(map[string]domaintodo.Todo)}
}

func (r *TodoRepository) Create(_ context.Context, t domaintodo.Todo) (domaintodo.Todo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	id := strconv.FormatUint(r.seq.Add(1), 10)
	t.ID = id
	r.items[id] = t
	return t, nil
}

func (r *TodoRepository) GetByID(_ context.Context, id string) (domaintodo.Todo, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	t, ok := r.items[id]
	if !ok {
		return domaintodo.Todo{}, domaintodo.ErrNotFound
	}
	return t, nil
}

func (r *TodoRepository) List(_ context.Context) ([]domaintodo.Todo, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]domaintodo.Todo, 0, len(r.items))
	for _, t := range r.items {
		result = append(result, t)
	}
	return result, nil
}

func (r *TodoRepository) Update(_ context.Context, t domaintodo.Todo) (domaintodo.Todo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.items[t.ID]; !ok {
		return domaintodo.Todo{}, domaintodo.ErrNotFound
	}
	r.items[t.ID] = t
	return t, nil
}

func (r *TodoRepository) Delete(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.items[id]; !ok {
		return domaintodo.ErrNotFound
	}
	delete(r.items, id)
	return nil
}
