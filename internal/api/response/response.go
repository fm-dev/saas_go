package response

import (
	"go-clean-api/internal/domain/entity"

	"github.com/gin-gonic/gin"
)

type Task struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

func FromTask(task entity.Task) Task {
	return Task{ID: task.ID, Title: task.Title, Completed: task.Completed}
}

func Data(c *gin.Context, status int, data any) {
	c.JSON(status, gin.H{"data": data})
}

func Error(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"error": gin.H{"message": message}})
}
