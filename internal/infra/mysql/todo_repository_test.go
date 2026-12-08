package mysql_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"my-todo/internal/domain"
	"my-todo/internal/infra/mysql"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTodoRepository_Create(t *testing.T) {
	client := SetupTestDB(t)
	repo := mysql.NewTodoRepository(client)
	ctx := context.Background()

	todo, err := domain.NewTodo("買い物", "", nil)
	assert.NoError(t, err)

	err = repo.Create(ctx, todo)
	assert.NoError(t, err)
}

func TestTodoRepository_List(t *testing.T) {
	client := SetupTestDB(t)
	repo := mysql.NewTodoRepository(client)
	ctx := context.Background()

	dueDate := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	titles := []string{"買い物", "掃除", "洗濯"}
	for _, title := range titles {
		todo, err := domain.NewTodo(title, title+"のメモ", &dueDate)
		require.NoError(t, err)
		err = repo.Create(ctx, todo)
		require.NoError(t, err)
	}

	result, err := repo.List(ctx, domain.ListParams{
		Pagination: domain.PaginationParams{Page: 1, Limit: 2},
	})

	assert.NoError(t, err)
	assert.Equal(t, 2, len(result.Todos))
	assert.Equal(t, 3, result.Total)
	assert.True(t, result.HasNext)
	for _, todo := range result.Todos {
		assert.Equal(t, todo.Title+"のメモ", todo.Description)
		assert.Equal(t, &dueDate, todo.DueDate)
	}
}

func TestTodoRepository_List_Status(t *testing.T) {
	client := SetupTestDB(t)
	repo := mysql.NewTodoRepository(client)
	ctx := context.Background()

	for _, status := range []domain.Status{domain.StatusDone, domain.StatusPending, domain.StatusPending} {
		todo, err := domain.NewTodo("買い物", "", nil)
		require.NoError(t, err)
		require.NoError(t, todo.ChangeStatus(status))
		require.NoError(t, repo.Create(ctx, todo))
	}

	statusPtr := func(s domain.Status) *domain.Status { return &s }

	t.Run("pendingで絞り込む", func(t *testing.T) {
		result, err := repo.List(ctx, domain.ListParams{
			Pagination: domain.PaginationParams{Page: 1, Limit: 20},
			Filter:     &domain.FilterParams{Status: statusPtr(domain.StatusPending)},
		})

		assert.NoError(t, err)
		assert.Len(t, result.Todos, 2)
		assert.Equal(t, 2, result.Total)
		assert.False(t, result.HasNext)
		for _, todo := range result.Todos {
			assert.Equal(t, domain.StatusPending, todo.Status)
		}
	})

	t.Run("pendingで絞り込み、次のページがある", func(t *testing.T) {
		result, err := repo.List(ctx, domain.ListParams{
			Pagination: domain.PaginationParams{Page: 1, Limit: 1},
			Filter:     &domain.FilterParams{Status: statusPtr(domain.StatusPending)},
		})

		require.NoError(t, err)
		require.Len(t, result.Todos, 1)
		assert.Equal(t, 2, result.Total)
		assert.True(t, result.HasNext)
		assert.Equal(t, domain.StatusPending, result.Todos[0].Status)
	})

	t.Run("該当なし", func(t *testing.T) {
		result, err := repo.List(ctx, domain.ListParams{
			Pagination: domain.PaginationParams{Page: 1, Limit: 20},
			Filter:     &domain.FilterParams{Status: statusPtr(domain.StatusInProgress)},
		})

		assert.NoError(t, err)
		assert.Empty(t, result.Todos)
		assert.Equal(t, 0, result.Total)
		assert.False(t, result.HasNext)
	})
}

func TestTodoRepository_FindByID(t *testing.T) {
	client := SetupTestDB(t)
	repo := mysql.NewTodoRepository(client)
	ctx := context.Background()

	dueDate := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	todo, err := domain.NewTodo("買い物", "牛乳と卵", &dueDate)
	require.NoError(t, err)
	require.NoError(t, repo.Create(ctx, todo))

	t.Run("正常系", func(t *testing.T) {
		got, err := repo.FindByID(ctx, todo.ID)
		require.NoError(t, err)
		assert.Equal(t, todo.ID, got.ID)
		assert.Equal(t, todo.Title, got.Title)
		assert.Equal(t, "牛乳と卵", got.Description)
		assert.Equal(t, todo.Status, got.Status)
		assert.Equal(t, &dueDate, got.DueDate)
		assert.WithinDuration(t, todo.CreatedAt, got.CreatedAt, time.Second)
	})

	t.Run("due_date未設定", func(t *testing.T) {
		noDue, err := domain.NewTodo("掃除", "", nil)
		require.NoError(t, err)
		require.NoError(t, repo.Create(ctx, noDue))

		got, err := repo.FindByID(ctx, noDue.ID)
		require.NoError(t, err)
		assert.Nil(t, got.DueDate)
	})

	t.Run("not found", func(t *testing.T) {
		got, err := repo.FindByID(ctx, uuid.New())
		assert.Nil(t, got)
		assert.ErrorIs(t, err, domain.ErrNotFound)
	})
}

func TestTodoRepository_Update(t *testing.T) {
	client := SetupTestDB(t)
	repo := mysql.NewTodoRepository(client)
	ctx := context.Background()

	todo, err := domain.NewTodo("買い物", "メモ", nil)
	require.NoError(t, err)
	require.NoError(t, repo.Create(ctx, todo))
	dueDate := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	next := time.Date(2027, 1, 15, 0, 0, 0, 0, time.UTC)

	t.Run("正常系", func(t *testing.T) {
		err := repo.Update(ctx, todo.ID, func(target *domain.Todo) error {
			if err := target.ChangeTitle("掃除"); err != nil {
				return err
			}
			if err := target.ChangeDescription("床と窓"); err != nil {
				return err
			}
			if err := target.ChangeStatus(domain.StatusDone); err != nil {
				return err
			}
			target.ChangeDueDate(&dueDate)
			return nil
		})
		require.NoError(t, err)

		got, err := repo.FindByID(ctx, todo.ID)
		require.NoError(t, err)
		assert.Equal(t, "掃除", got.Title)
		assert.Equal(t, "床と窓", got.Description)
		assert.Equal(t, domain.StatusDone, got.Status)
		assert.Equal(t, &dueDate, got.DueDate)
	})

	t.Run("due_dateを変更", func(t *testing.T) {
		require.NoError(t, repo.Update(ctx, todo.ID, func(target *domain.Todo) error {
			target.ChangeDueDate(&next)
			return nil
		}))

		got, err := repo.FindByID(ctx, todo.ID)
		require.NoError(t, err)
		assert.Equal(t, &next, got.DueDate)
	})

	t.Run("due_dateを解除", func(t *testing.T) {
		require.NoError(t, repo.Update(ctx, todo.ID, func(target *domain.Todo) error {
			target.ChangeDueDate(nil)
			return nil
		}))

		got, err := repo.FindByID(ctx, todo.ID)
		require.NoError(t, err)
		assert.Nil(t, got.DueDate)
	})

	t.Run("fnがエラーなら保存しない", func(t *testing.T) {
		errFn := errors.New("fn error")
		err := repo.Update(ctx, todo.ID, func(target *domain.Todo) error {
			if err := target.ChangeTitle("洗濯"); err != nil {
				return err
			}
			return errFn
		})
		assert.ErrorIs(t, err, errFn)

		got, err := repo.FindByID(ctx, todo.ID)
		require.NoError(t, err)
		assert.Equal(t, "掃除", got.Title)
	})

	t.Run("fnの中でIDを書き換えても引数のIDの行を更新する", func(t *testing.T) {
		other, err := domain.NewTodo("別のTodo", "", nil)
		require.NoError(t, err)
		require.NoError(t, repo.Create(ctx, other))

		require.NoError(t, repo.Update(ctx, todo.ID, func(target *domain.Todo) error {
			target.ID = other.ID
			return target.ChangeTitle("書き換え")
		}))

		got, err := repo.FindByID(ctx, todo.ID)
		require.NoError(t, err)
		assert.Equal(t, "書き換え", got.Title)
		gotOther, err := repo.FindByID(ctx, other.ID)
		require.NoError(t, err)
		assert.Equal(t, "別のTodo", gotOther.Title)
	})

	t.Run("not found", func(t *testing.T) {
		called := false
		err := repo.Update(ctx, uuid.New(), func(*domain.Todo) error {
			called = true
			return nil
		})
		assert.ErrorIs(t, err, domain.ErrNotFound)
		assert.False(t, called)
	})
}

func TestTodoRepository_Update_Concurrent(t *testing.T) {
	client := SetupTestDB(t)
	repo := mysql.NewTodoRepository(client)
	ctx := context.Background()

	todo, err := domain.NewTodo("買い物", "", nil)
	require.NoError(t, err)
	require.NoError(t, repo.Create(ctx, todo))

	aInFn := make(chan struct{})
	bInFn := make(chan struct{})
	var errA, errB error
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		errA = repo.Update(ctx, todo.ID, func(target *domain.Todo) error {
			close(aInFn)
			// ロックがなければ、A が fn の中にいる間に B の fn が呼ばれる。
			// ロックがあれば B は A のコミットまで待たされるので、一定時間で先へ進む
			select {
			case <-bInFn:
			case <-time.After(500 * time.Millisecond):
			}
			return target.ChangeTitle("掃除")
		})
	}()
	go func() {
		defer wg.Done()
		<-aInFn
		errB = repo.Update(ctx, todo.ID, func(target *domain.Todo) error {
			close(bInFn)
			return target.ChangeStatus(domain.StatusDone)
		})
	}()
	wg.Wait()
	require.NoError(t, errA)
	require.NoError(t, errB)

	got, err := repo.FindByID(ctx, todo.ID)
	require.NoError(t, err)
	assert.Equal(t, "掃除", got.Title)
	assert.Equal(t, domain.StatusDone, got.Status)
}

func TestTodoRepository_Delete(t *testing.T) {
	client := SetupTestDB(t)
	repo := mysql.NewTodoRepository(client)
	ctx := context.Background()

	todo, err := domain.NewTodo("買い物", "", nil)
	require.NoError(t, err)
	require.NoError(t, repo.Create(ctx, todo))

	t.Run("正常系", func(t *testing.T) {
		err := repo.Delete(ctx, todo.ID)
		require.NoError(t, err)

		got, err := repo.FindByID(ctx, todo.ID)
		assert.Nil(t, got)
		assert.ErrorIs(t, err, domain.ErrNotFound)
	})

	t.Run("not found", func(t *testing.T) {
		err := repo.Delete(ctx, uuid.New())
		assert.ErrorIs(t, err, domain.ErrNotFound)
	})
}
