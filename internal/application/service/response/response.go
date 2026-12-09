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
	*Pagination
}

type Pagination struct {
	Page     int   `json:"page"`
	PageSize int   `json:"pageSize"`
	Total    int64 `json:"total"`
}

func Data(c *gin.Context, status int, data any) {
	c.JSON(status, Envelope{Status: status, Message: http.StatusText(status), Data: data})
}

func List(c *gin.Context, data any, pagination Pagination) {
	const status = http.StatusOK
	c.JSON(status, Envelope{
		Status: status, Message: http.StatusText(status), Data: data, Pagination: &pagination,
	})
}

func Error(c *gin.Context, status int, code, message string) {
	c.JSON(status, Envelope{Status: status, Message: message, ErrorCode: code})
}
