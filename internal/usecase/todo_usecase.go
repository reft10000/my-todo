package usecase

import (
	"context"
	"fmt"
	"my-todo/internal/domain"
	"time"

	"github.com/google/uuid"
)

var ErrNoUpdateFields = &domain.AppError{Kind: domain.ErrorKindInvalid, Message: "bad request"}

type TodoUsecase struct {
	create *CreateTodo
	list   *ListTodos
	get    *GetTodo
	update *UpdateTodo
	delete *DeleteTodo
}

func NewTodoUsecase(repo domain.TodoRepository) *TodoUsecase {
	return &TodoUsecase{
		create: NewCreateTodo(repo),
		list:   NewListTodos(repo),
		get:    NewGetTodo(repo),
		update: NewUpdateTodo(repo, repo),
		delete: NewDeleteTodo(repo),
	}
}

func (u *TodoUsecase) Create(ctx context.Context, title, description string, dueDate *time.Time) (*domain.Todo, error) {
	return u.create.Execute(ctx, title, description, dueDate)
}

func (u *TodoUsecase) List(ctx context.Context, input ListInput) (*domain.ListResult[domain.Todo], error) {
	return u.list.Execute(ctx, input)
}

func (u *TodoUsecase) Get(ctx context.Context, id uuid.UUID) (*domain.Todo, error) {
	return u.get.Execute(ctx, id)
}

func (u *TodoUsecase) Update(ctx context.Context, id uuid.UUID, input UpdateInput) (*domain.Todo, error) {
	return u.update.Execute(ctx, id, input)
}

func (u *TodoUsecase) Delete(ctx context.Context, id uuid.UUID) error {
	return u.delete.Execute(ctx, id)
}

type CreateTodo struct {
	creator domain.TodoCreator
}

func NewCreateTodo(creator domain.TodoCreator) *CreateTodo {
	return &CreateTodo{creator: creator}
}

func (u *CreateTodo) Execute(ctx context.Context, title, description string, dueDate *time.Time) (*domain.Todo, error) {
	todo, err := domain.NewTodo(title, description, dueDate)
	if err != nil {
		return nil, fmt.Errorf("failed to create todo: %w", err)
	}
	if err := u.creator.Create(ctx, todo); err != nil {
		return nil, fmt.Errorf("failed to save todo: %w", err)
	}
	return todo, nil
}

type ListInput struct {
	Page   int
	Limit  int
	Status *string
}

type ListTodos struct {
	lister domain.TodoLister
}

func NewListTodos(lister domain.TodoLister) *ListTodos {
	return &ListTodos{lister: lister}
}

func (u *ListTodos) Execute(ctx context.Context, input ListInput) (*domain.ListResult[domain.Todo], error) {
	params := domain.ListParams{
		Pagination: domain.PaginationParams{
			Page:  input.Page,
			Limit: input.Limit,
		},
	}
	if input.Status != nil {
		status, err := domain.ParseStatus(*input.Status)
		if err != nil {
			return nil, err
		}
		params.Filter = &domain.FilterParams{Status: &status}
	}
	result, err := u.lister.List(ctx, params)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

type GetTodo struct {
	finder domain.TodoFinder
}

func NewGetTodo(finder domain.TodoFinder) *GetTodo {
	return &GetTodo{finder: finder}
}

func (u *GetTodo) Execute(ctx context.Context, id uuid.UUID) (*domain.Todo, error) {
	todo, err := u.finder.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get todo: %w", err)
	}
	return todo, nil
}

type UpdateInput struct {
	Title        *string
	Description  *string
	Status       *string
	DueDate      *time.Time
	ClearDueDate bool
}

type UpdateTodo struct {
	finder  domain.TodoFinder
	updater domain.TodoUpdater
}

func NewUpdateTodo(finder domain.TodoFinder, updater domain.TodoUpdater) *UpdateTodo {
	return &UpdateTodo{finder: finder, updater: updater}
}

func (u *UpdateTodo) Execute(ctx context.Context, id uuid.UUID, input UpdateInput) (*domain.Todo, error) {
	if input.Title == nil && input.Description == nil && input.Status == nil && input.DueDate == nil && !input.ClearDueDate {
		return nil, ErrNoUpdateFields
	}
	todo, err := u.finder.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get todo: %w", err)
	}
	if input.Title != nil {
		if err := todo.ChangeTitle(*input.Title); err != nil {
			return nil, err
		}
	}
	if input.Description != nil {
		if err := todo.ChangeDescription(*input.Description); err != nil {
			return nil, err
		}
	}
	if input.Status != nil {
		if err := todo.ChangeStatus(domain.Status(*input.Status)); err != nil {
			return nil, err
		}
	}
	if input.DueDate != nil {
		todo.ChangeDueDate(input.DueDate)
	}
	if input.ClearDueDate {
		todo.ChangeDueDate(nil)
	}
	if err := u.updater.Update(ctx, todo); err != nil {
		return nil, fmt.Errorf("failed to update todo: %w", err)
	}
	return todo, nil
}

type DeleteTodo struct {
	deleter domain.TodoDeleter
}

func NewDeleteTodo(deleter domain.TodoDeleter) *DeleteTodo {
	return &DeleteTodo{deleter: deleter}
}

func (u *DeleteTodo) Execute(ctx context.Context, id uuid.UUID) error {
	if err := u.deleter.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete todo: %w", err)
	}
	return nil
}
