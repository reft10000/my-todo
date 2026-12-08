package domain

import (
	"context"

	"github.com/google/uuid"
)

type ListParams struct {
	Pagination PaginationParams
	Filter     *FilterParams
	Sort       *SortParams
}

type PaginationParams struct {
	Page  int
	Limit int
}

type FilterParams struct {
	Status *Status
	UserID *string
}

type SortParams struct {
	Field string
	Desc  bool
}

type ListResult[t Todo] struct {
	Todos   []t
	Total   int
	Page    int
	Limit   int
	HasNext bool
}

type TodoCreator interface {
	Create(ctx context.Context, todo *Todo) error
}

type TodoLister interface {
	List(ctx context.Context, params ListParams) (ListResult[Todo], error)
}

type TodoFinder interface {
	FindByID(ctx context.Context, id uuid.UUID) (*Todo, error)
}

type TodoUpdater interface {
	Update(ctx context.Context, id uuid.UUID, fn func(*Todo) error) error
}

type TodoDeleter interface {
	Delete(ctx context.Context, id uuid.UUID) error
}
