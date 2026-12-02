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

var (
	ErrBadRequest     = &domain.AppError{Kind: domain.ErrorKindInvalid, Message: "bad request"}
	ErrInvalidDueDate = &domain.AppError{Kind: domain.ErrorKindInvalid, Message: "invalid due_date"}
)

type TodoUsecaseInterface interface {
	Create(ctx context.Context, title, description string, dueDate *time.Time) (*domain.Todo, error)
	List(ctx context.Context, input usecase.ListInput) (*domain.ListResult[domain.Todo], error)
	Get(ctx context.Context, id uuid.UUID) (*domain.Todo, error)
	Update(ctx context.Context, id uuid.UUID, input usecase.UpdateInput) (*domain.Todo, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type TodoHandler struct {
	usecase TodoUsecaseInterface
}

func NewTodoHandler(uc TodoUsecaseInterface) *TodoHandler {
	return &TodoHandler{usecase: uc}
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
	todo, err := h.usecase.Create(c.Request.Context(), req.Title, req.Description, dueDate)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, createTodoResponse{
		ID:          todo.ID.String(),
		Title:       todo.Title,
		Description: todo.Description,
		Status:      string(todo.Status),
		DueDate:     formatDueDate(todo.DueDate),
	})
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

	result, err := h.usecase.List(c.Request.Context(), usecase.ListInput{
		Page:  page,
		Limit: limit,
	})
	if err != nil {
		c.Error(err)
		return
	}

	todos := make([]createTodoResponse, len(result.Todos))
	for i, t := range result.Todos {
		todos[i] = createTodoResponse{
			ID:          t.ID.String(),
			Title:       t.Title,
			Description: t.Description,
			Status:      string(t.Status),
			DueDate:     formatDueDate(t.DueDate),
		}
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

	todo, err := h.usecase.Get(c.Request.Context(), id)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, createTodoResponse{
		ID:          todo.ID.String(),
		Title:       todo.Title,
		Description: todo.Description,
		Status:      string(todo.Status),
		DueDate:     formatDueDate(todo.DueDate),
	})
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

	todo, err := h.usecase.Update(c.Request.Context(), id, usecase.UpdateInput{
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

	c.JSON(http.StatusOK, createTodoResponse{
		ID:          todo.ID.String(),
		Title:       todo.Title,
		Description: todo.Description,
		Status:      string(todo.Status),
		DueDate:     formatDueDate(todo.DueDate),
	})
}

func (h *TodoHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.Error(ErrBadRequest)
		return
	}

	if err := h.usecase.Delete(c.Request.Context(), id); err != nil {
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
	if err != nil {
		return nil, ErrInvalidDueDate
	}
	return &d, nil
}

func formatDueDate(dueDate *time.Time) *string {
	if dueDate == nil {
		return nil
	}
	s := dueDate.Format(dueDateLayout)
	return &s
}
