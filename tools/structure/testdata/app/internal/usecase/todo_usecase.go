package usecase

import (
	"context"

	"my-todo/tools/structure/testdata/app/internal/domain"
)

type CreateTodo struct {
	creator domain.TodoCreator
}

func NewCreateTodo(creator domain.TodoCreator) *CreateTodo {
	return &CreateTodo{creator: creator}
}

func (u *CreateTodo) Execute(ctx context.Context, title string) (*domain.Todo, error) {
	todo := &domain.Todo{ID: "1", Title: title}
	if err := u.creator.Create(ctx, todo); err != nil {
		return nil, err
	}
	return todo, nil
}

type ListTodos struct {
	lister domain.TodoLister
}

func NewListTodos(lister domain.TodoLister) *ListTodos {
	return &ListTodos{lister: lister}
}

func (u *ListTodos) Execute(ctx context.Context, limit int) ([]domain.Todo, int, error) {
	return u.lister.List(ctx, limit)
}

type GetTodo struct {
	finder domain.TodoFinder
}

func NewGetTodo(finder domain.TodoFinder) *GetTodo {
	return &GetTodo{finder: finder}
}

func (u *GetTodo) Execute(ctx context.Context, id string) (*domain.Todo, error) {
	return u.finder.FindByID(ctx, id)
}

type UpdateTodo struct {
	updater domain.TodoUpdater
}

func NewUpdateTodo(updater domain.TodoUpdater) *UpdateTodo {
	return &UpdateTodo{updater: updater}
}

func (u *UpdateTodo) Execute(ctx context.Context, id, title string) error {
	return u.updater.Update(ctx, id, func(todo *domain.Todo) error {
		return todo.ChangeTitle(title)
	})
}

type DeleteTodo struct {
	deleter domain.TodoDeleter
}

func NewDeleteTodo(deleter domain.TodoDeleter) *DeleteTodo {
	return &DeleteTodo{deleter: deleter}
}

func (u *DeleteTodo) Execute(ctx context.Context, id string) error {
	return u.deleter.Delete(ctx, id)
}
