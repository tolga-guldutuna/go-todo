package todo

import (
	"context"
	"errors"
	"testing"
)

type serviceRepository struct {
	Repository
	create func(context.Context, string, string) (*Todo, error)
	update func(context.Context, int, UpdateFields) (*Todo, error)
}

func (r serviceRepository) Create(ctx context.Context, title, description string) (*Todo, error) {
	return r.create(ctx, title, description)
}

func (r serviceRepository) Update(ctx context.Context, id int, fields UpdateFields) (*Todo, error) {
	return r.update(ctx, id, fields)
}

func TestServiceRejectsBlankTitleBeforePersistence(t *testing.T) {
	svc := NewService(serviceRepository{})
	for _, title := range []string{"", " \t\n", "\u2003"} {
		_, err := svc.AddTodo(context.Background(), title, "")
		if !errors.Is(err, ErrInvalidTitle) {
			t.Errorf("create with title %q: got %v, want ErrInvalidTitle", title, err)
		}
		_, err = svc.UpdateTodo(context.Background(), 42, UpdateFields{Title: &title})
		if !errors.Is(err, ErrInvalidTitle) {
			t.Errorf("update with title %q: got %v, want ErrInvalidTitle", title, err)
		}
	}
}

func TestServiceForwardsExplicitEmptyAndFalseUpdateValues(t *testing.T) {
	description, done := "", false
	want := &Todo{ID: 42, Title: "Keep existing title"}
	svc := NewService(serviceRepository{update: func(_ context.Context, id int, fields UpdateFields) (*Todo, error) {
		if id != 42 || fields.Title != nil || fields.Description == nil || *fields.Description != "" ||
			fields.IsDone == nil || *fields.IsDone {
			t.Fatalf("unexpected partial update for ID %d: %+v", id, fields)
		}
		return want, nil
	}})
	got, err := svc.UpdateTodo(context.Background(), 42, UpdateFields{Description: &description, IsDone: &done})
	if err != nil || got != want {
		t.Fatalf("got (%v, %v), want (%v, nil)", got, err, want)
	}
}

func TestServiceReturnsRepositoryUpdateError(t *testing.T) {
	svc := NewService(serviceRepository{update: func(_ context.Context, _ int, _ UpdateFields) (*Todo, error) {
		return nil, ErrNotFound
	}})
	got, err := svc.UpdateTodo(context.Background(), 42, UpdateFields{})
	if got != nil || !errors.Is(err, ErrNotFound) {
		t.Fatalf("got (%v, %v), want (nil, ErrNotFound)", got, err)
	}
}
