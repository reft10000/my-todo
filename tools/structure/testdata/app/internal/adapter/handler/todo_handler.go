package handler

import (
	"context"
	"net/http"
	"strconv"

	"my-todo/tools/structure/testdata/app/internal/domain"

	"github.com/gin-gonic/gin"
)

type CreateTodoUsecase interface {
	Execute(ctx context.Context, title string) (*domain.Todo, error)
}

type ListTodosUsecase interface {
	Execute(ctx context.Context, limit int) ([]domain.Todo, int, error)
}

type GetTodoUsecase interface {
	Execute(ctx context.Context, id string) (*domain.Todo, error)
}

type UpdateTodoUsecase interface {
	Execute(ctx context.Context, id, title string) error
}

type DeleteTodoUsecase interface {
	Execute(ctx context.Context, id string) error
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

func (h *TodoHandler) Create(c *gin.Context) {
	todo, err := h.usecases.Create.Execute(c.Request.Context(), c.PostForm("title"))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, todo)
}

func (h *TodoHandler) List(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	todos, total, err := h.usecases.List.Execute(c.Request.Context(), limit)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"todos": todos, "total": total})
}

func (h *TodoHandler) Get(c *gin.Context) {
	todo, err := h.usecases.Get.Execute(c.Request.Context(), c.Param("id"))
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, todo)
}

func (h *TodoHandler) Update(c *gin.Context) {
	if err := h.usecases.Update.Execute(c.Request.Context(), c.Param("id"), c.PostForm("title")); err != nil {
		_ = c.Error(err)
		return
	}
	c.Status(http.StatusOK)
}

func (h *TodoHandler) Delete(c *gin.Context) {
	if err := h.usecases.Delete.Execute(c.Request.Context(), c.Param("id")); err != nil {
		_ = c.Error(err)
		return
	}
	c.Status(http.StatusNoContent)
}
