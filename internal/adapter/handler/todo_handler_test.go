package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"my-todo/internal/adapter/handler"
	"my-todo/internal/domain"
	"my-todo/internal/usecase"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockCreateTodo struct {
	mock.Mock
}

func (m *mockCreateTodo) Execute(ctx context.Context, title, description string, dueDate *time.Time) (*domain.Todo, error) {
	args := m.Called(ctx, title, description, dueDate)

	var todo *domain.Todo
	if args.Get(0) != nil {
		todo = args.Get(0).(*domain.Todo)
	}
	return todo, args.Error(1)
}

func TestTodoHandler_Create(t *testing.T) {
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)

	title := "invalid"
	body := `{"title":"` + title + `"}`
	c.Request = httptest.NewRequest("POST", "/todos", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	mockUc := new(mockCreateTodo)
	mockUc.On("Execute", mock.Anything, title, "", (*time.Time)(nil)).Return(nil, domain.ErrInvalidTitle)

	h := handler.NewTodoHandler(handler.TodoUsecases{Create: mockUc})

	h.Create(c)

	assert.True(t, c.Errors.Last() != nil)
	assert.ErrorIs(t, c.Errors.Last().Err, domain.ErrInvalidTitle)
}

func TestTodoHandler_Create_Description(t *testing.T) {
	tests := []struct {
		name            string
		body            string
		wantDescription string
	}{
		{"指定あり", `{"title":"買い物","description":"牛乳と卵"}`, "牛乳と卵"},
		{"省略", `{"title":"買い物"}`, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest("POST", "/todos", strings.NewReader(tt.body))
			c.Request.Header.Set("Content-Type", "application/json")

			created := &domain.Todo{ID: uuid.New(), Title: "買い物", Description: tt.wantDescription, Status: domain.StatusPending}
			mockUc := new(mockCreateTodo)
			mockUc.On("Execute", mock.Anything, "買い物", tt.wantDescription, (*time.Time)(nil)).Return(created, nil)

			h := handler.NewTodoHandler(handler.TodoUsecases{Create: mockUc})
			h.Create(c)

			mockUc.AssertExpectations(t)
			assert.Nil(t, c.Errors.Last())
			assert.Equal(t, http.StatusCreated, rec.Code)
			var body map[string]string
			assert.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
			assert.Equal(t, tt.wantDescription, body["description"])
		})
	}
}

func TestTodoHandler_Create_DueDate(t *testing.T) {
	dueDate := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name        string
		body        string
		wantDueDate *time.Time
		wantResp    any
	}{
		{"指定あり", `{"title":"買い物","due_date":"2026-12-31"}`, &dueDate, "2026-12-31"},
		{"省略", `{"title":"買い物"}`, nil, nil},
		{"null", `{"title":"買い物","due_date":null}`, nil, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest("POST", "/todos", strings.NewReader(tt.body))
			c.Request.Header.Set("Content-Type", "application/json")

			created := &domain.Todo{ID: uuid.New(), Title: "買い物", Status: domain.StatusPending, DueDate: tt.wantDueDate}
			mockUc := new(mockCreateTodo)
			mockUc.On("Execute", mock.Anything, "買い物", "", tt.wantDueDate).Return(created, nil)

			h := handler.NewTodoHandler(handler.TodoUsecases{Create: mockUc})
			h.Create(c)

			mockUc.AssertExpectations(t)
			assert.Nil(t, c.Errors.Last())
			assert.Equal(t, http.StatusCreated, rec.Code)
			var body map[string]any
			assert.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
			assert.Contains(t, body, "due_date")
			assert.Equal(t, tt.wantResp, body["due_date"])
		})
	}
}

func TestTodoHandler_Create_InvalidDueDate(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		wantErr error
	}{
		{"スラッシュ区切り", `{"title":"買い物","due_date":"2026/12/31"}`, handler.ErrInvalidDueDate},
		{"存在しない日付", `{"title":"買い物","due_date":"2026-02-30"}`, handler.ErrInvalidDueDate},
		{"時刻付き", `{"title":"買い物","due_date":"2026-12-31T00:00:00Z"}`, handler.ErrInvalidDueDate},
		{"空文字", `{"title":"買い物","due_date":""}`, handler.ErrInvalidDueDate},
		{"0001-01-01", `{"title":"買い物","due_date":"0001-01-01"}`, handler.ErrInvalidDueDate},
		{"999年", `{"title":"買い物","due_date":"0999-12-31"}`, handler.ErrInvalidDueDate},
		{"数値", `{"title":"買い物","due_date":20261231}`, handler.ErrBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest("POST", "/todos", strings.NewReader(tt.body))
			c.Request.Header.Set("Content-Type", "application/json")

			mockUc := new(mockCreateTodo)
			h := handler.NewTodoHandler(handler.TodoUsecases{Create: mockUc})
			h.Create(c)

			mockUc.AssertNotCalled(t, "Execute", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
			assert.NotNil(t, c.Errors.Last())
			assert.ErrorIs(t, c.Errors.Last().Err, tt.wantErr)
		})
	}
}

type mockListTodos struct {
	mock.Mock
}

func (m *mockListTodos) Execute(ctx context.Context, input usecase.ListInput) (*domain.ListResult[domain.Todo], error) {
	args := m.Called(ctx, input)

	var result *domain.ListResult[domain.Todo]
	if args.Get(0) != nil {
		result = args.Get(0).(*domain.ListResult[domain.Todo])
	}
	return result, args.Error(1)
}

func TestTodoHandler_List(t *testing.T) {
	dueDate := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name       string
		query      string
		mockResult *domain.ListResult[domain.Todo]
		mockErr    error
		wantErr    bool
		wantStatus int
	}{
		{
			name:  "正常系",
			query: "?page=1&limit=20",
			mockResult: &domain.ListResult[domain.Todo]{
				Todos:   []domain.Todo{{Title: "買い物", Description: "牛乳と卵", DueDate: &dueDate}, {Title: "掃除"}},
				Total:   2,
				Page:    1,
				Limit:   20,
				HasNext: false,
			},
			mockErr:    nil,
			wantErr:    false,
			wantStatus: http.StatusOK,
		},
		{
			name:       "pageが不正",
			query:      "?page=0&limit=20",
			mockResult: nil,
			mockErr:    nil,
			wantErr:    true,
			wantStatus: 0,
		},
		{
			name:       "limitが不正",
			query:      "?page=1&limit=0",
			mockResult: nil,
			mockErr:    nil,
			wantErr:    true,
			wantStatus: 0,
		},
		{
			name:       "limitが上限超過",
			query:      "?page=1&limit=101",
			mockResult: nil,
			mockErr:    nil,
			wantErr:    true,
			wantStatus: 0,
		},
		{
			name:       "DB error",
			query:      "?page=1&limit=20",
			mockResult: nil,
			mockErr:    errors.New("db error"),
			wantErr:    true,
			wantStatus: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest("GET", "/todos"+tt.query, nil)

			mockUc := new(mockListTodos)
			input := usecase.ListInput{Page: 1, Limit: 20}
			mockUc.On("Execute", mock.Anything, input).Return(tt.mockResult, tt.mockErr)

			h := handler.NewTodoHandler(handler.TodoUsecases{List: mockUc})
			h.List(c)

			if tt.wantErr {
				assert.True(t, c.Errors.Last() != nil)
			} else {
				assert.Nil(t, c.Errors.Last())
				assert.Equal(t, tt.wantStatus, rec.Code)
				var body struct {
					Todos []map[string]any `json:"todos"`
				}
				assert.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
				assert.Len(t, body.Todos, len(tt.mockResult.Todos))
				for i, todo := range tt.mockResult.Todos {
					assert.Contains(t, body.Todos[i], "description")
					assert.Equal(t, todo.Description, body.Todos[i]["description"])
					assert.Contains(t, body.Todos[i], "due_date")
				}
				assert.Equal(t, "2026-12-31", body.Todos[0]["due_date"])
				assert.Nil(t, body.Todos[1]["due_date"])
			}
		})
	}
}

func TestTodoHandler_List_Status(t *testing.T) {
	strPtr := func(s string) *string { return &s }

	tests := []struct {
		name       string
		query      string
		wantStatus *string
		mockErr    error
	}{
		{"pending", "?status=pending", strPtr("pending"), nil},
		{"空文字は省略と区別する", "?status=", strPtr(""), nil},
		{"省略", "", nil, nil},
		{"複数指定は最初の値を使う", "?status=pending&status=done", strPtr("pending"), nil},
		{"usecaseが不正なステータスを返す", "?status=unknown", strPtr("unknown"), domain.ErrInvalidStatus},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest("GET", "/todos"+tt.query, nil)

			var result *domain.ListResult[domain.Todo]
			if tt.mockErr == nil {
				result = &domain.ListResult[domain.Todo]{Todos: []domain.Todo{}, Page: 1, Limit: 20}
			}
			mockUc := new(mockListTodos)
			input := usecase.ListInput{Page: 1, Limit: 20, Status: tt.wantStatus}
			mockUc.On("Execute", mock.Anything, input).Return(result, tt.mockErr)

			h := handler.NewTodoHandler(handler.TodoUsecases{List: mockUc})
			h.List(c)

			mockUc.AssertExpectations(t)
			if tt.mockErr != nil {
				assert.ErrorIs(t, c.Errors.Last(), tt.mockErr)
				return
			}
			assert.Nil(t, c.Errors.Last())
			assert.Equal(t, http.StatusOK, rec.Code)
		})
	}
}

type mockGetTodo struct {
	mock.Mock
}

func (m *mockGetTodo) Execute(ctx context.Context, id uuid.UUID) (*domain.Todo, error) {
	args := m.Called(ctx, id)

	var todo *domain.Todo
	if args.Get(0) != nil {
		todo = args.Get(0).(*domain.Todo)
	}
	return todo, args.Error(1)
}

func TestTodoHandler_Get(t *testing.T) {
	id := uuid.New()
	dueDate := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	found := &domain.Todo{ID: id, Title: "買い物", Description: "牛乳と卵", Status: domain.StatusPending, DueDate: &dueDate}

	tests := []struct {
		name       string
		paramID    string
		callUc     bool
		mockResult *domain.Todo
		mockErr    error
		wantErr    error
		wantStatus int
	}{
		{
			name:       "正常系",
			paramID:    id.String(),
			callUc:     true,
			mockResult: found,
			mockErr:    nil,
			wantErr:    nil,
			wantStatus: http.StatusOK,
		},
		{
			name:       "idが不正",
			paramID:    "abc",
			callUc:     false,
			mockResult: nil,
			mockErr:    nil,
			wantErr:    handler.ErrBadRequest,
			wantStatus: 0,
		},
		{
			name:       "not found",
			paramID:    id.String(),
			callUc:     true,
			mockResult: nil,
			mockErr:    domain.ErrNotFound,
			wantErr:    domain.ErrNotFound,
			wantStatus: 0,
		},
		{
			name:       "DB error",
			paramID:    id.String(),
			callUc:     true,
			mockResult: nil,
			mockErr:    errors.New("db error"),
			wantErr:    errors.New("db error"),
			wantStatus: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest("GET", "/todos/"+tt.paramID, nil)
			c.Params = gin.Params{{Key: "id", Value: tt.paramID}}

			mockUc := new(mockGetTodo)
			if tt.callUc {
				mockUc.On("Execute", mock.Anything, id).Return(tt.mockResult, tt.mockErr)
			}

			h := handler.NewTodoHandler(handler.TodoUsecases{Get: mockUc})
			h.Get(c)

			mockUc.AssertExpectations(t)
			if tt.wantErr != nil {
				assert.True(t, c.Errors.Last() != nil)
				if errors.Is(tt.wantErr, handler.ErrBadRequest) || errors.Is(tt.wantErr, domain.ErrNotFound) {
					assert.ErrorIs(t, c.Errors.Last().Err, tt.wantErr)
				}
				return
			}

			assert.Nil(t, c.Errors.Last())
			assert.Equal(t, tt.wantStatus, rec.Code)
			var body map[string]any
			assert.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
			assert.Equal(t, id.String(), body["id"])
			assert.Equal(t, "買い物", body["title"])
			assert.Equal(t, "牛乳と卵", body["description"])
			assert.Equal(t, "pending", body["status"])
			assert.Equal(t, "2026-12-31", body["due_date"])
		})
	}
}

type mockUpdateTodo struct {
	mock.Mock
}

func (m *mockUpdateTodo) Execute(ctx context.Context, id uuid.UUID, input usecase.UpdateInput) (*domain.Todo, error) {
	args := m.Called(ctx, id, input)

	var todo *domain.Todo
	if args.Get(0) != nil {
		todo = args.Get(0).(*domain.Todo)
	}
	return todo, args.Error(1)
}

func TestTodoHandler_Update(t *testing.T) {
	id := uuid.New()
	title := "掃除"
	description := "牛乳と卵"
	emptyDescription := ""
	status := "done"
	dueDate := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	updated := &domain.Todo{ID: id, Title: title, Description: description, Status: domain.StatusDone, DueDate: &dueDate}

	tests := []struct {
		name       string
		paramID    string
		body       string
		callUc     bool
		input      usecase.UpdateInput
		mockResult *domain.Todo
		mockErr    error
		wantErr    error
		wantStatus int
	}{
		{
			name:       "正常系",
			paramID:    id.String(),
			body:       `{"title":"掃除","status":"done"}`,
			callUc:     true,
			input:      usecase.UpdateInput{Title: &title, Status: &status},
			mockResult: updated,
			wantStatus: http.StatusOK,
		},
		{
			name:       "descriptionを指定",
			paramID:    id.String(),
			body:       `{"description":"牛乳と卵"}`,
			callUc:     true,
			input:      usecase.UpdateInput{Description: &description},
			mockResult: updated,
			wantStatus: http.StatusOK,
		},
		{
			name:       "descriptionを空文字で指定",
			paramID:    id.String(),
			body:       `{"description":""}`,
			callUc:     true,
			input:      usecase.UpdateInput{Description: &emptyDescription},
			mockResult: updated,
			wantStatus: http.StatusOK,
		},
		{
			name:       "due_dateを指定",
			paramID:    id.String(),
			body:       `{"due_date":"2026-12-31"}`,
			callUc:     true,
			input:      usecase.UpdateInput{DueDate: &dueDate},
			mockResult: updated,
			wantStatus: http.StatusOK,
		},
		{
			name:       "due_dateをnullで解除",
			paramID:    id.String(),
			body:       `{"due_date":null}`,
			callUc:     true,
			input:      usecase.UpdateInput{ClearDueDate: true},
			mockResult: updated,
			wantStatus: http.StatusOK,
		},
		{
			name:    "due_dateの形式が不正",
			paramID: id.String(),
			body:    `{"due_date":"2026/12/31"}`,
			callUc:  false,
			wantErr: handler.ErrInvalidDueDate,
		},
		{
			name:    "due_dateが数値",
			paramID: id.String(),
			body:    `{"due_date":20261231}`,
			callUc:  false,
			wantErr: handler.ErrBadRequest,
		},
		{
			name:    "idが不正",
			paramID: "abc",
			body:    `{"title":"掃除"}`,
			callUc:  false,
			wantErr: handler.ErrBadRequest,
		},
		{
			name:    "JSONが不正",
			paramID: id.String(),
			body:    `{"title":`,
			callUc:  false,
			wantErr: handler.ErrBadRequest,
		},
		{
			name:    "not found",
			paramID: id.String(),
			body:    `{"status":"done"}`,
			callUc:  true,
			input:   usecase.UpdateInput{Status: &status},
			mockErr: domain.ErrNotFound,
			wantErr: domain.ErrNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest("PATCH", "/todos/"+tt.paramID, strings.NewReader(tt.body))
			c.Request.Header.Set("Content-Type", "application/json")
			c.Params = gin.Params{{Key: "id", Value: tt.paramID}}

			mockUc := new(mockUpdateTodo)
			if tt.callUc {
				mockUc.On("Execute", mock.Anything, id, tt.input).Return(tt.mockResult, tt.mockErr)
			}

			h := handler.NewTodoHandler(handler.TodoUsecases{Update: mockUc})
			h.Update(c)

			mockUc.AssertExpectations(t)
			if tt.wantErr != nil {
				assert.True(t, c.Errors.Last() != nil)
				assert.ErrorIs(t, c.Errors.Last().Err, tt.wantErr)
				return
			}

			assert.Nil(t, c.Errors.Last())
			assert.Equal(t, tt.wantStatus, rec.Code)
			var body map[string]any
			assert.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
			assert.Equal(t, id.String(), body["id"])
			assert.Equal(t, "掃除", body["title"])
			assert.Equal(t, "牛乳と卵", body["description"])
			assert.Equal(t, "done", body["status"])
			assert.Equal(t, "2026-12-31", body["due_date"])
		})
	}
}

type mockDeleteTodo struct {
	mock.Mock
}

func (m *mockDeleteTodo) Execute(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func TestTodoHandler_Delete(t *testing.T) {
	id := uuid.New()

	tests := []struct {
		name       string
		paramID    string
		callUc     bool
		mockErr    error
		wantErr    error
		wantStatus int
	}{
		{
			name:       "正常系",
			paramID:    id.String(),
			callUc:     true,
			wantStatus: http.StatusNoContent,
		},
		{
			name:    "idが不正",
			paramID: "abc",
			callUc:  false,
			wantErr: handler.ErrBadRequest,
		},
		{
			name:    "not found",
			paramID: id.String(),
			callUc:  true,
			mockErr: domain.ErrNotFound,
			wantErr: domain.ErrNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest("DELETE", "/todos/"+tt.paramID, nil)
			c.Params = gin.Params{{Key: "id", Value: tt.paramID}}

			mockUc := new(mockDeleteTodo)
			if tt.callUc {
				mockUc.On("Execute", mock.Anything, id).Return(tt.mockErr)
			}

			h := handler.NewTodoHandler(handler.TodoUsecases{Delete: mockUc})
			h.Delete(c)

			mockUc.AssertExpectations(t)
			if tt.wantErr != nil {
				assert.True(t, c.Errors.Last() != nil)
				assert.ErrorIs(t, c.Errors.Last().Err, tt.wantErr)
				return
			}

			assert.Nil(t, c.Errors.Last())
			assert.Equal(t, tt.wantStatus, c.Writer.Status())
			assert.Empty(t, rec.Body.String())
		})
	}
}
