package middleware

import (
	"log/slog"
	"net/http"

	"saas-go/internal/application/service/response"

	"github.com/gin-gonic/gin"
)

func Recovery(log *slog.Logger) gin.HandlerFunc {
	return gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, recovered any) {
		log.Error("recover HTTP panic", "panic", recovered)
		c.Abort()
		if !c.Writer.Written() {
			response.Error(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "internal server error")
		}
	})
}
