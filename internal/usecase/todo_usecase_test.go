package usecase_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"my-todo/internal/domain"
	"my-todo/internal/usecase"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

type mockTodoRepository struct {
	CreateFunc   func(ctx context.Context, todo *domain.Todo) error
	ListFunc     func(ctx context.Context, params domain.ListParams) (domain.ListResult[domain.Todo], error)
	FindByIDFunc func(ctx context.Context, id uuid.UUID) (*domain.Todo, error)
	UpdateFunc   func(ctx context.Context, id uuid.UUID, fn func(*domain.Todo) error) error
	DeleteFunc   func(ctx context.Context, id uuid.UUID) error
}

func (m *mockTodoRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return m.DeleteFunc(ctx, id)
}

func (m *mockTodoRepository) Update(ctx context.Context, id uuid.UUID, fn func(*domain.Todo) error) error {
	return m.UpdateFunc(ctx, id, fn)
}

func (m *mockTodoRepository) Create(ctx context.Context, todo *domain.Todo) error {
	return m.CreateFunc(ctx, todo)
}

func (m *mockTodoRepository) List(ctx context.Context, params domain.ListParams) (domain.ListResult[domain.Todo], error) {
	return m.ListFunc(ctx, params)
}

func (m *mockTodoRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Todo, error) {
	return m.FindByIDFunc(ctx, id)
}

func TestCreateTodo(t *testing.T) {
	errDB := errors.New("db error")
	dueDate := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name        string
		title       string
		description string
		dueDate     *time.Time
		repoErr     error
		wantErr     error
		wantCreate  bool
	}{
		{"正常系", "買い物", "牛乳と卵", &dueDate, nil, nil, true},
		{"due_date未設定", "買い物", "", nil, nil, nil, true},
		{"タイトル空", "", "", nil, nil, domain.ErrInvalidTitle, false},
		{"description長すぎ", "買い物", strings.Repeat("あ", 1001), nil, nil, domain.ErrInvalidDescription, false},
		{"DB error", "買い物", "", nil, errDB, errDB, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var created *domain.Todo
			repo := &mockTodoRepository{
				CreateFunc: func(ctx context.Context, todo *domain.Todo) error {
					created = todo
					return tt.repoErr
				},
			}
			uc := usecase.NewCreateTodo(repo)
			todo, err := uc.Execute(context.Background(), tt.title, tt.description, tt.dueDate)

			assert.Equal(t, tt.wantCreate, created != nil)
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Nil(t, todo)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.title, created.Title)
			assert.Equal(t, tt.description, created.Description)
			assert.Equal(t, tt.dueDate, created.DueDate)
			assert.Equal(t, created, todo)
		})
	}
}

func TestListTodos(t *testing.T) {
	tests := []struct {
		name    string
		input   usecase.ListInput
		mock    domain.ListResult[domain.Todo]
		repoErr error
		wantErr bool
	}{
		{
			name:  "正常系",
			input: usecase.ListInput{Page: 1, Limit: 20},
			mock: domain.ListResult[domain.Todo]{
				Todos:   []domain.Todo{{Title: "買い物"}, {Title: "掃除"}},
				Total:   2,
				Page:    1,
				Limit:   20,
				HasNext: false,
			},
			repoErr: nil,
			wantErr: false,
		},
		{
			name:    "DB error",
			input:   usecase.ListInput{Page: 1, Limit: 20},
			mock:    domain.ListResult[domain.Todo]{},
			repoErr: errors.New("db error"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockTodoRepository{
				ListFunc: func(ctx context.Context, params domain.ListParams) (domain.ListResult[domain.Todo], error) {
					return tt.mock, tt.repoErr
				},
			}
			ctx := context.Background()
			uc := usecase.NewListTodos(repo)
			result, err := uc.Execute(ctx, tt.input)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.mock.Total, result.Total)
				assert.Equal(t, len(tt.mock.Todos), len(result.Todos))
			}
		})
	}
}

func TestListTodos_Status(t *testing.T) {
	strPtr := func(s string) *string { return &s }
	statusPtr := func(s domain.Status) *domain.Status { return &s }

	tests := []struct {
		name       string
		status     *string
		wantFilter *domain.FilterParams
		wantErr    error
	}{
		{"指定なし", nil, nil, nil},
		{"done", strPtr("done"), &domain.FilterParams{Status: statusPtr(domain.StatusDone)}, nil},
		{"不正な値", strPtr("unknown"), nil, domain.ErrInvalidStatus},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var called bool
			var gotParams domain.ListParams
			repo := &mockTodoRepository{
				ListFunc: func(ctx context.Context, params domain.ListParams) (domain.ListResult[domain.Todo], error) {
					called = true
					gotParams = params
					return domain.ListResult[domain.Todo]{}, nil
				},
			}
			uc := usecase.NewListTodos(repo)

			_, err := uc.Execute(context.Background(), usecase.ListInput{Page: 1, Limit: 20, Status: tt.status})

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.False(t, called)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.wantFilter, gotParams.Filter)
		})
	}
}

func TestGetTodo(t *testing.T) {
	id := uuid.New()
	found := &domain.Todo{ID: id, Title: "買い物", Status: domain.StatusPending}

	tests := []struct {
		name     string
		mock     *domain.Todo
		repoErr  error
		wantErr  error
		wantTodo *domain.Todo
	}{
		{"正常系", found, nil, nil, found},
		{"not found", nil, domain.ErrNotFound, domain.ErrNotFound, nil},
		{"DB error", nil, errors.New("db error"), errors.New("db error"), nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockTodoRepository{
				FindByIDFunc: func(ctx context.Context, gotID uuid.UUID) (*domain.Todo, error) {
					assert.Equal(t, id, gotID)
					return tt.mock, tt.repoErr
				},
			}
			uc := usecase.NewGetTodo(repo)
			todo, err := uc.Execute(context.Background(), id)
			if tt.wantErr != nil {
				assert.Error(t, err)
				assert.Nil(t, todo)
				if errors.Is(tt.wantErr, domain.ErrNotFound) {
					assert.ErrorIs(t, err, domain.ErrNotFound)
				}
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.wantTodo, todo)
			}
		})
	}
}

func TestUpdateTodo(t *testing.T) {
	id := uuid.New()
	ptr := func(s string) *string { return &s }
	errDB := errors.New("db error")
	current := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	next := time.Date(2027, 1, 15, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name       string
		input      usecase.UpdateInput
		findErr    error
		updateErr  error
		wantErr    error
		wantUpdate bool
		wantTitle  string
		wantDesc   string
		wantStatus domain.Status
		wantDue    *time.Time
	}{
		{
			name:       "タイトルのみ",
			input:      usecase.UpdateInput{Title: ptr("掃除")},
			wantUpdate: true,
			wantTitle:  "掃除",
			wantDesc:   "メモ",
			wantStatus: domain.StatusPending,
			wantDue:    &current,
		},
		{
			name:       "ステータスのみ",
			input:      usecase.UpdateInput{Status: ptr("done")},
			wantUpdate: true,
			wantTitle:  "買い物",
			wantDesc:   "メモ",
			wantStatus: domain.StatusDone,
			wantDue:    &current,
		},
		{
			name:       "両方",
			input:      usecase.UpdateInput{Title: ptr("掃除"), Status: ptr("in_progress")},
			wantUpdate: true,
			wantTitle:  "掃除",
			wantDesc:   "メモ",
			wantStatus: domain.StatusInProgress,
			wantDue:    &current,
		},
		{
			name:       "descriptionのみ",
			input:      usecase.UpdateInput{Description: ptr("牛乳と卵")},
			wantUpdate: true,
			wantTitle:  "買い物",
			wantDesc:   "牛乳と卵",
			wantStatus: domain.StatusPending,
			wantDue:    &current,
		},
		{
			name:       "descriptionを空にする",
			input:      usecase.UpdateInput{Description: ptr("")},
			wantUpdate: true,
			wantTitle:  "買い物",
			wantDesc:   "",
			wantStatus: domain.StatusPending,
			wantDue:    &current,
		},
		{
			name:       "due_dateのみ",
			input:      usecase.UpdateInput{DueDate: &next},
			wantUpdate: true,
			wantTitle:  "買い物",
			wantDesc:   "メモ",
			wantStatus: domain.StatusPending,
			wantDue:    &next,
		},
		{
			name:       "due_dateを解除する",
			input:      usecase.UpdateInput{ClearDueDate: true},
			wantUpdate: true,
			wantTitle:  "買い物",
			wantDesc:   "メモ",
			wantStatus: domain.StatusPending,
			wantDue:    nil,
		},
		{
			name:    "すべて未指定",
			input:   usecase.UpdateInput{},
			wantErr: usecase.ErrNoUpdateFields,
		},
		{
			name:    "タイトル不正",
			input:   usecase.UpdateInput{Title: ptr("   ")},
			wantErr: domain.ErrInvalidTitle,
		},
		{
			name:    "ステータス不正",
			input:   usecase.UpdateInput{Status: ptr("foo")},
			wantErr: domain.ErrInvalidStatus,
		},
		{
			name:    "description不正",
			input:   usecase.UpdateInput{Description: ptr(strings.Repeat("あ", 1001))},
			wantErr: domain.ErrInvalidDescription,
		},
		{
			name:    "not found",
			input:   usecase.UpdateInput{Title: ptr("掃除")},
			findErr: domain.ErrNotFound,
			wantErr: domain.ErrNotFound,
		},
		{
			name:       "DB error",
			input:      usecase.UpdateInput{Title: ptr("掃除")},
			updateErr:  errDB,
			wantErr:    errDB,
			wantUpdate: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			updateCalled := false
			// repository と同じく、読み込み → fn → 保存の順に動かし、fn がエラーなら保存しない
			repo := &mockTodoRepository{
				UpdateFunc: func(ctx context.Context, gotID uuid.UUID, fn func(*domain.Todo) error) error {
					assert.Equal(t, id, gotID)
					if tt.findErr != nil {
						return tt.findErr
					}
					todo := &domain.Todo{ID: id, Title: "買い物", Description: "メモ", Status: domain.StatusPending, DueDate: &current}
					if err := fn(todo); err != nil {
						return err
					}
					updateCalled = true
					return tt.updateErr
				},
			}
			uc := usecase.NewUpdateTodo(repo)
			todo, err := uc.Execute(context.Background(), id, tt.input)

			assert.Equal(t, tt.wantUpdate, updateCalled)
			if tt.wantErr != nil {
				assert.Error(t, err)
				assert.Nil(t, todo)
				assert.ErrorIs(t, err, tt.wantErr)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, id, todo.ID)
			assert.Equal(t, tt.wantTitle, todo.Title)
			assert.Equal(t, tt.wantDesc, todo.Description)
			assert.Equal(t, tt.wantStatus, todo.Status)
			assert.Equal(t, tt.wantDue, todo.DueDate)
		})
	}
}

func TestDeleteTodo(t *testing.T) {
	id := uuid.New()

	tests := []struct {
		name    string
		repoErr error
		wantErr error
	}{
		{"正常系", nil, nil},
		{"not found", domain.ErrNotFound, domain.ErrNotFound},
		{"DB error", errors.New("db error"), errors.New("db error")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockTodoRepository{
				DeleteFunc: func(ctx context.Context, gotID uuid.UUID) error {
					assert.Equal(t, id, gotID)
					return tt.repoErr
				},
			}
			uc := usecase.NewDeleteTodo(repo)
			err := uc.Execute(context.Background(), id)
			if tt.wantErr != nil {
				assert.Error(t, err)
				if errors.Is(tt.wantErr, domain.ErrNotFound) {
					assert.ErrorIs(t, err, domain.ErrNotFound)
				}
				return
			}
			assert.NoError(t, err)
		})
	}
}
