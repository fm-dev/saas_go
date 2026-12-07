package request

import "go-clean-api/internal/application/dto"

type TaskBody struct {
	Title     string `json:"title" binding:"required"`
	Completed bool   `json:"completed"`
}

func (body TaskBody) Input() dto.TaskInput {
	return dto.TaskInput{Title: body.Title, Completed: body.Completed}
}

type TaskID struct {
	ID int64 `uri:"id" binding:"required,gt=0"`
}

type TaskPage struct {
	Limit  int `form:"limit,default=20" binding:"gte=1,lte=100"`
	Offset int `form:"offset,default=0" binding:"gte=0"`
}
