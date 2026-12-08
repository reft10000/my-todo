package mysql

import (
	"context"
	"fmt"
	"my-todo/internal/domain"
	"my-todo/internal/infra/ent"
	ent_todo "my-todo/internal/infra/ent/todo"

	"github.com/google/uuid"
)

var (
	_ domain.TodoCreator = (*TodoRepository)(nil)
	_ domain.TodoLister  = (*TodoRepository)(nil)
	_ domain.TodoFinder  = (*TodoRepository)(nil)
	_ domain.TodoUpdater = (*TodoRepository)(nil)
	_ domain.TodoDeleter = (*TodoRepository)(nil)
)

type TodoRepository struct {
	client *ent.Client
}

func NewTodoRepository(client *ent.Client) *TodoRepository {
	return &TodoRepository{client: client}
}

func (r *TodoRepository) Create(ctx context.Context, todo *domain.Todo) error {
	_, err := r.client.Todo.
		Create().
		SetID(todo.ID).
		SetTitle(todo.Title).
		SetDescription(todo.Description).
		SetStatus(ent_todo.Status(todo.Status)).
		SetNillableDueDate(todo.DueDate).
		SetCreatedAt(todo.CreatedAt).
		Save(ctx)
	if err != nil {
		return fmt.Errorf("failed to create todo: %w", err)
	}
	return nil
}

func (r *TodoRepository) List(ctx context.Context, params domain.ListParams) (domain.ListResult[domain.Todo], error) {
	query := r.client.Todo.Query()
	if params.Filter != nil && params.Filter.Status != nil {
		query = query.Where(ent_todo.StatusEQ(ent_todo.Status(*params.Filter.Status)))
	}

	total, err := query.Count(ctx)
	if err != nil {
		return domain.ListResult[domain.Todo]{}, err
	}

	offset := (params.Pagination.Page - 1) * params.Pagination.Limit
	todos, err := query.
		Order(ent.Asc("created_at")).
		Limit(params.Pagination.Limit).
		Offset(offset).
		All(ctx)
	if err != nil {
		return domain.ListResult[domain.Todo]{}, err
	}

	items := make([]domain.Todo, len(todos))
	for i, t := range todos {
		items[i] = toDomainTodo(t)
	}

	return domain.ListResult[domain.Todo]{
		Todos:   items,
		Total:   total,
		Page:    params.Pagination.Page,
		Limit:   params.Pagination.Limit,
		HasNext: offset+len(todos) < total,
	}, nil
}

func (r *TodoRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Todo, error) {
	t, err := r.client.Todo.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("failed to find todo: %w", err)
	}
	todo := toDomainTodo(t)
	return &todo, nil
}

func (r *TodoRepository) Update(ctx context.Context, id uuid.UUID, fn func(*domain.Todo) error) error {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	// 途中で return したときに戻す。コミットした後の Rollback は何もしない
	defer func() { _ = tx.Rollback() }()

	// 読み込みから保存までの間に別の更新が割り込まないよう、行ロックを取る
	t, err := tx.Todo.Query().Where(ent_todo.ID(id)).ForUpdate().Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return domain.ErrNotFound
		}
		return fmt.Errorf("failed to find todo: %w", err)
	}
	todo := toDomainTodo(t)
	if err := fn(&todo); err != nil {
		return err
	}
	update := tx.Todo.
		UpdateOneID(todo.ID).
		SetTitle(todo.Title).
		SetDescription(todo.Description).
		SetStatus(ent_todo.Status(todo.Status))
	if todo.DueDate != nil {
		update.SetDueDate(*todo.DueDate)
	} else {
		update.ClearDueDate()
	}
	if _, err := update.Save(ctx); err != nil {
		if ent.IsNotFound(err) {
			return domain.ErrNotFound
		}
		return fmt.Errorf("failed to update todo: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	return nil
}

func (r *TodoRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if err := r.client.Todo.DeleteOneID(id).Exec(ctx); err != nil {
		if ent.IsNotFound(err) {
			return domain.ErrNotFound
		}
		return fmt.Errorf("failed to delete todo: %w", err)
	}
	return nil
}

func toDomainTodo(t *ent.Todo) domain.Todo {
	return domain.Todo{
		ID:          t.ID,
		Title:       t.Title,
		Description: t.Description,
		Status:      domain.Status(t.Status),
		DueDate:     t.DueDate,
		CreatedAt:   t.CreatedAt,
	}
}
