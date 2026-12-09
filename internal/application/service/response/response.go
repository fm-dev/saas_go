package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Envelope struct {
	Status    int    `json:"status"`
	Message   string `json:"message"`
	Data      any    `json:"data"`
	ErrorCode string `json:"errorCode,omitempty"`
}

func Data(c *gin.Context, status int, data any) {
	c.JSON(status, Envelope{Status: status, Message: http.StatusText(status), Data: data})
}

func Error(c *gin.Context, status int, code, message string) {
	c.JSON(status, Envelope{Status: status, Message: message, ErrorCode: code})
}
