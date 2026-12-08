package router

import (
	"net/http"

	"my-todo/tools/structure/testdata/app/internal/adapter/handler"

	"github.com/gin-gonic/gin"
)

func SetupRouter(todoHandler *handler.TodoHandler) *gin.Engine {
	router := gin.Default()
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	router.POST("/todos", todoHandler.Create)
	router.GET("/todos", todoHandler.List)
	router.GET("/todos/:id", todoHandler.Get)
	router.PATCH("/todos/:id", todoHandler.Update)
	router.DELETE("/todos/:id", todoHandler.Delete)
	return router
}
