package domain

import (
	"context"
	"errors"
)

type Todo struct {
	ID    string
	Title string
}

func (t *Todo) ChangeTitle(title string) error {
	if title == "" {
		return errors.New("invalid title")
	}
	t.Title = title
	return nil
}

type TodoCreator interface {
	Create(ctx context.Context, todo *Todo) error
}

type TodoLister interface {
	List(ctx context.Context, limit int) ([]Todo, int, error)
}

type TodoFinder interface {
	FindByID(ctx context.Context, id string) (*Todo, error)
}

type TodoUpdater interface {
	Update(ctx context.Context, id string, fn func(*Todo) error) error
}

type TodoDeleter interface {
	Delete(ctx context.Context, id string) error
}
