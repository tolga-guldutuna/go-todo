package todo

import (
	"context"
	"errors"
	"strings"
)

var (
	ErrNotFound     = errors.New("todo not found")
	ErrInvalidTitle = errors.New("title cannot be empty")
)

type Service interface {
	GetTodos(ctx context.Context) ([]Todo, error)
	GetTodo(ctx context.Context, id int) (*Todo, error)
	AddTodo(ctx context.Context, title, description string) (*Todo, error)
	UpdateTodo(ctx context.Context, id int, fields UpdateFields) (*Todo, error)
	DeleteTodo(ctx context.Context, id int) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) GetTodos(ctx context.Context) ([]Todo, error) {
	return s.repo.GetAll(ctx)
}

func (s *service) GetTodo(ctx context.Context, id int) (*Todo, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *service) AddTodo(ctx context.Context, title, description string) (*Todo, error) {
	if strings.TrimSpace(title) == "" {
		return nil, ErrInvalidTitle
	}
	return s.repo.Create(ctx, title, description)
}

func (s *service) UpdateTodo(ctx context.Context, id int, fields UpdateFields) (*Todo, error) {
	if fields.Title != nil && strings.TrimSpace(*fields.Title) == "" {
		return nil, ErrInvalidTitle
	}
	return s.repo.Update(ctx, id, fields)
}

func (s *service) DeleteTodo(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}
