package mysql

import (
	"context"
	"fmt"

	"my-todo/tools/structure/testdata/app/internal/domain"
	"my-todo/tools/structure/testdata/app/internal/infra/ent"
	ent_todo "my-todo/tools/structure/testdata/app/internal/infra/ent/todo"
)

func NewClient(dsn string) (*ent.Client, error) {
	client, err := ent.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	if err := client.Schema.Create(context.Background()); err != nil {
		return nil, err
	}
	return client, nil
}

type TodoRepository struct {
	client *ent.Client
}

func NewTodoRepository(client *ent.Client) *TodoRepository {
	return &TodoRepository{client: client}
}

func (r *TodoRepository) Create(ctx context.Context, todo *domain.Todo) error {
	_, err := r.client.Todo.Create().SetID(todo.ID).SetTitle(todo.Title).Save(ctx)
	return err
}

func (r *TodoRepository) List(ctx context.Context, limit int) ([]domain.Todo, int, error) {
	query := r.client.Todo.Query()
	total, err := query.Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	todos, err := query.Limit(limit).All(ctx)
	if err != nil {
		return nil, 0, err
	}
	items := make([]domain.Todo, len(todos))
	for i, t := range todos {
		items[i] = toDomainTodo(t)
	}
	return items, total, nil
}

func (r *TodoRepository) FindByID(ctx context.Context, id string) (*domain.Todo, error) {
	t, err := r.client.Todo.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, fmt.Errorf("not found: %w", err)
		}
		return nil, err
	}
	todo := toDomainTodo(t)
	return &todo, nil
}

func (r *TodoRepository) Update(ctx context.Context, id string, fn func(*domain.Todo) error) error {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	t, err := tx.Todo.Query().Where(ent_todo.ID(id)).ForUpdate().Only(ctx)
	if err != nil {
		return err
	}
	todo := toDomainTodo(t)
	if err := fn(&todo); err != nil {
		return err
	}
	if _, err := tx.Todo.UpdateOneID(id).SetTitle(todo.Title).Save(ctx); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *TodoRepository) Delete(ctx context.Context, id string) error {
	return r.client.Todo.DeleteOneID(id).Exec(ctx)
}

func toDomainTodo(t *ent.Todo) domain.Todo {
	return domain.Todo{ID: t.ID, Title: t.Title}
}
