package todo

import (
	"context"

	domaintodo "todo/internal/domain/todo"
)

type Service struct {
	repo domaintodo.Repository
}

func NewService(repo domaintodo.Repository) *Service {
	return &Service{repo: repo}
}

type CreateTodoInput struct {
	UserID      int64
	Title       string
	Description string
}

type UpdateTodoInput struct {
	ID          string
	Title       string
	Description string
}

func (s *Service) Create(ctx context.Context, in CreateTodoInput) (domaintodo.Todo, error) {
	t, err := domaintodo.New(in.Title, in.Description)
	if err != nil {
		return domaintodo.Todo{}, err
	}
	return s.repo.Create(ctx, t)
}

func (s *Service) Get(ctx context.Context, id string) (domaintodo.Todo, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]domaintodo.Todo, error) {
	return s.repo.List(ctx)
}

func (s *Service) Update(ctx context.Context, in UpdateTodoInput) (domaintodo.Todo, error) {
	t, err := s.repo.GetByID(ctx, in.ID)
	if err != nil {
		return domaintodo.Todo{}, err
	}
	if err := t.Update(in.Title, in.Description); err != nil {
		return domaintodo.Todo{}, err
	}
	return s.repo.Update(ctx, t)
}

func (s *Service) Complete(ctx context.Context, id string) (domaintodo.Todo, error) {
	t, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return domaintodo.Todo{}, err
	}
	if err := t.Complete(); err != nil {
		return domaintodo.Todo{}, err
	}
	return s.repo.Update(ctx, t)
}

func (s *Service) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}
