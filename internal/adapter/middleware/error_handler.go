package middleware

import (
	"errors"
	"my-todo/internal/domain"
	"net/http"

	"github.com/gin-gonic/gin"
)

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) == 0 {
			return
		}

		err := c.Errors.Last().Err
		var appErr *domain.AppError
		if errors.As(err, &appErr) {
			if status, ok := statusByKind[appErr.Kind]; ok {
				c.JSON(status, gin.H{"error": appErr.Message})
				return
			}
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}

var statusByKind = map[domain.ErrorKind]int{
	domain.ErrorKindInvalid:  http.StatusBadRequest,
	domain.ErrorKindNotFound: http.StatusNotFound,
}
