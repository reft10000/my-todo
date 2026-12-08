package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"my-todo/internal/domain"
	"my-todo/internal/usecase"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// maxListLimit は一覧取得で1ページに返す件数の上限
const maxListLimit = 100

const dueDateLayout = "2006-01-02"

// minDueDateYear はMySQLのDATE型がサポートする範囲の下限。
// 0001-01-01 はGoのゼロ値になり、ドライバが '0000-00-00' として送ってMySQLに拒否される
const minDueDateYear = 1000

var (
	ErrBadRequest     = &domain.AppError{Kind: domain.ErrorKindInvalid, Message: "bad request"}
	ErrInvalidDueDate = &domain.AppError{Kind: domain.ErrorKindInvalid, Message: "invalid due_date"}
)

type CreateTodoUsecase interface {
	Execute(ctx context.Context, title, description string, dueDate *time.Time) (*domain.Todo, error)
}

type ListTodosUsecase interface {
	Execute(ctx context.Context, input usecase.ListInput) (*domain.ListResult[domain.Todo], error)
}

type GetTodoUsecase interface {
	Execute(ctx context.Context, id uuid.UUID) (*domain.Todo, error)
}

type UpdateTodoUsecase interface {
	Execute(ctx context.Context, id uuid.UUID, input usecase.UpdateInput) (*domain.Todo, error)
}

type DeleteTodoUsecase interface {
	Execute(ctx context.Context, id uuid.UUID) error
}

type TodoUsecases struct {
	Create CreateTodoUsecase
	List   ListTodosUsecase
	Get    GetTodoUsecase
	Update UpdateTodoUsecase
	Delete DeleteTodoUsecase
}

type TodoHandler struct {
	usecases TodoUsecases
}

func NewTodoHandler(usecases TodoUsecases) *TodoHandler {
	return &TodoHandler{usecases: usecases}
}

type createTodoRequest struct {
	Title       string  `json:"title" binding:"required"`
	Description string  `json:"description"`
	DueDate     *string `json:"due_date"`
}

type updateTodoRequest struct {
	Title       *string        `json:"title"`
	Description *string        `json:"description"`
	Status      *string        `json:"status"`
	DueDate     nullableString `json:"due_date"`
}

// *string だけではキーの省略と null を区別できないため、UnmarshalJSON が呼ばれたかで「キーあり」を判定する。
// null のときも UnmarshalJSON は呼ばれる
type nullableString struct {
	Set   bool
	Value *string
}

func (n *nullableString) UnmarshalJSON(data []byte) error {
	n.Set = true
	return json.Unmarshal(data, &n.Value)
}

type createTodoResponse struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Status      string  `json:"status"`
	DueDate     *string `json:"due_date"`
}

type listTodoResponse struct {
	Todos   []createTodoResponse `json:"todos"`
	Total   int                  `json:"total"`
	Page    int                  `json:"page"`
	Limit   int                  `json:"limit"`
	HasNext bool                 `json:"has_next"`
}

func (h *TodoHandler) Create(c *gin.Context) {
	var req createTodoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(ErrBadRequest)
		return
	}
	dueDate, err := parseDueDate(req.DueDate)
	if err != nil {
		c.Error(err)
		return
	}
	todo, err := h.usecases.Create.Execute(c.Request.Context(), req.Title, req.Description, dueDate)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, toTodoResponse(*todo))
}

func (h *TodoHandler) List(c *gin.Context) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		c.Error(ErrBadRequest)
		return
	}
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if err != nil || limit < 1 || limit > maxListLimit {
		c.Error(ErrBadRequest)
		return
	}

	input := usecase.ListInput{Page: page, Limit: limit}
	if status, ok := c.GetQuery("status"); ok {
		input.Status = &status
	}

	result, err := h.usecases.List.Execute(c.Request.Context(), input)
	if err != nil {
		c.Error(err)
		return
	}

	todos := make([]createTodoResponse, len(result.Todos))
	for i, t := range result.Todos {
		todos[i] = toTodoResponse(t)
	}

	c.JSON(http.StatusOK, listTodoResponse{
		Todos:   todos,
		Total:   result.Total,
		Page:    result.Page,
		Limit:   result.Limit,
		HasNext: result.HasNext,
	})
}

func (h *TodoHandler) Get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.Error(ErrBadRequest)
		return
	}

	todo, err := h.usecases.Get.Execute(c.Request.Context(), id)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, toTodoResponse(*todo))
}

func (h *TodoHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.Error(ErrBadRequest)
		return
	}

	var req updateTodoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(ErrBadRequest)
		return
	}

	dueDate, err := parseDueDate(req.DueDate.Value)
	if err != nil {
		c.Error(err)
		return
	}

	todo, err := h.usecases.Update.Execute(c.Request.Context(), id, usecase.UpdateInput{
		Title:        req.Title,
		Description:  req.Description,
		Status:       req.Status,
		DueDate:      dueDate,
		ClearDueDate: req.DueDate.Set && req.DueDate.Value == nil,
	})
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, toTodoResponse(*todo))
}

func (h *TodoHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.Error(ErrBadRequest)
		return
	}

	if err := h.usecases.Delete.Execute(c.Request.Context(), id); err != nil {
		c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}

func parseDueDate(s *string) (*time.Time, error) {
	if s == nil {
		return nil, nil
	}
	d, err := time.Parse(dueDateLayout, *s)
	if err != nil || d.Year() < minDueDateYear {
		return nil, ErrInvalidDueDate
	}
	return &d, nil
}

func toTodoResponse(todo domain.Todo) createTodoResponse {
	var dueDate *string
	if todo.DueDate != nil {
		d := todo.DueDate.Format(dueDateLayout)
		dueDate = &d
	}
	return createTodoResponse{
		ID:          todo.ID.String(),
		Title:       todo.Title,
		Description: todo.Description,
		Status:      string(todo.Status),
		DueDate:     dueDate,
	}
}
