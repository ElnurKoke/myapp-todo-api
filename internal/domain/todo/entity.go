package todo

import (
	"errors"
	"strings"
	"time"
)

type Status string

const (
	StatusPending Status = "pending"
	StatusDone    Status = "done"
)

var (
	ErrInvalidTitle = errors.New("invalid title")
	ErrAlreadyDone  = errors.New("todo already completed")
)

// Todo is the domain entity for a task in the system.
type Todo struct {
	ID          string
	UserID      int64
	Title       string
	Description string
	Status      Status
	CreatedAt   time.Time
	UpdatedAt   time.Time
	CompletedAt *time.Time
}

func New(title, description string) (Todo, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Todo{}, ErrInvalidTitle
	}

	now := time.Now().UTC()
	return Todo{
		Title:       title,
		Description: strings.TrimSpace(description),
		Status:      StatusPending,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

func (t *Todo) Update(title, description string) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return ErrInvalidTitle
	}

	t.Title = title
	t.Description = strings.TrimSpace(description)
	t.UpdatedAt = time.Now().UTC()
	return nil
}

func (t *Todo) Complete() error {
	if t.Status == StatusDone {
		return ErrAlreadyDone
	}

	now := time.Now().UTC()
	t.Status = StatusDone
	t.CompletedAt = &now
	t.UpdatedAt = now
	return nil
}
