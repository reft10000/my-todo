package domain

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewTodo(t *testing.T) {
	todo, err := NewTodo("買い物", "牛乳と卵", nil)
	assert.NoError(t, err)
	assert.NotEmpty(t, todo.ID)
	assert.Equal(t, "買い物", todo.Title)
	assert.Equal(t, "牛乳と卵", todo.Description)
	assert.Equal(t, StatusPending, todo.Status)
}

func TestNewTodo_Description(t *testing.T) {
	tests := []struct {
		name        string
		description string
		wantErr     error
	}{
		{"空文字", "", nil},
		{"1000文字", strings.Repeat("あ", 1000), nil},
		{"1001文字", strings.Repeat("あ", 1001), ErrInvalidDescription},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			todo, err := NewTodo("買い物", tt.description, nil)
			if tt.wantErr != nil {
				assert.Nil(t, todo)
				assert.ErrorIs(t, err, tt.wantErr)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.description, todo.Description)
		})
	}
}

func TestNewTodo_DueDate(t *testing.T) {
	dueDate := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		dueDate *time.Time
	}{
		{"指定あり", &dueDate},
		{"未設定", nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			todo, err := NewTodo("買い物", "", tt.dueDate)
			assert.NoError(t, err)
			assert.Equal(t, tt.dueDate, todo.DueDate)
		})
	}
}

func TestNewTodo_InvalidTitle(t *testing.T) {
	tests := []struct {
		name  string
		title string
	}{
		{"空文字", ""},
		{"スペースのみ", "   "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			todo, err := NewTodo(tt.title, "", nil)
			assert.Nil(t, todo)
			assert.ErrorIs(t, err, ErrInvalidTitle)
		})
	}
}

func TestIsValidTitle(t *testing.T) {
	tests := []struct {
		name  string
		title string
		want  bool
	}{
		{"正常系", "買い物", true},
		{"空文字", "", false},
		{"スペースのみ", "   ", false},
		{"255文字", strings.Repeat("あ", 255), true},
		{"256文字", strings.Repeat("あ", 256), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, isValidTitle(tt.title))
		})
	}
}

func TestTodo_ChangeTitle(t *testing.T) {
	tests := []struct {
		name      string
		title     string
		wantErr   error
		wantTitle string
	}{
		{"正常系", "掃除", nil, "掃除"},
		{"空文字", "", ErrInvalidTitle, "買い物"},
		{"スペースのみ", "   ", ErrInvalidTitle, "買い物"},
		{"256文字", strings.Repeat("あ", 256), ErrInvalidTitle, "買い物"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			todo, err := NewTodo("買い物", "", nil)
			assert.NoError(t, err)

			err = todo.ChangeTitle(tt.title)
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, tt.wantTitle, todo.Title)
		})
	}
}

func TestTodo_ChangeDescription(t *testing.T) {
	tests := []struct {
		name            string
		description     string
		wantErr         error
		wantDescription string
	}{
		{"正常系", "牛乳と卵", nil, "牛乳と卵"},
		{"空文字", "", nil, ""},
		{"1001文字", strings.Repeat("あ", 1001), ErrInvalidDescription, "メモ"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			todo, err := NewTodo("買い物", "メモ", nil)
			assert.NoError(t, err)

			err = todo.ChangeDescription(tt.description)
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, tt.wantDescription, todo.Description)
		})
	}
}

func TestTodo_ChangeDueDate(t *testing.T) {
	current := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	next := time.Date(2027, 1, 15, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		initial *time.Time
		dueDate *time.Time
	}{
		{"未設定から設定", nil, &current},
		{"別の日付に変更", &current, &next},
		{"nilで解除", &current, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			todo, err := NewTodo("買い物", "", tt.initial)
			assert.NoError(t, err)

			todo.ChangeDueDate(tt.dueDate)
			assert.Equal(t, tt.dueDate, todo.DueDate)
		})
	}
}

func TestTodo_ChangeStatus(t *testing.T) {
	tests := []struct {
		name       string
		status     Status
		wantErr    error
		wantStatus Status
	}{
		{"pending", StatusPending, nil, StatusPending},
		{"in_progress", StatusInProgress, nil, StatusInProgress},
		{"done", StatusDone, nil, StatusDone},
		{"不正な値", Status("foo"), ErrInvalidStatus, StatusPending},
		{"空文字", Status(""), ErrInvalidStatus, StatusPending},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			todo, err := NewTodo("買い物", "", nil)
			assert.NoError(t, err)

			err = todo.ChangeStatus(tt.status)
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, tt.wantStatus, todo.Status)
		})
	}
}

func TestParseStatus(t *testing.T) {
	tests := []struct {
		name    string
		s       string
		want    Status
		wantErr error
	}{
		{"pending", "pending", StatusPending, nil},
		{"in_progress", "in_progress", StatusInProgress, nil},
		{"done", "done", StatusDone, nil},
		{"空文字", "", "", ErrInvalidStatus},
		{"不正な値", "unknown", "", ErrInvalidStatus},
		{"大文字", "DONE", "", ErrInvalidStatus},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseStatus(tt.s)
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
