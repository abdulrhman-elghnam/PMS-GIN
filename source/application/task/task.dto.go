package task

import (
	"time"

	"github.com/google/uuid"

	"app/source/database/model"
	"app/source/database/repository"
	"app/source/dependencies/pipe"
)

type details struct {
	repository.Card
	WorkspaceID uuid.UUID          `json:"workspaceId"`
	Description string             `json:"description"`
	CreatedBy   *repository.Person `json:"createdBy" gorm:"serializer:json"`
	CreatedAt   time.Time          `json:"createdAt"`
	UpdatedAt   time.Time          `json:"updatedAt"`
}

type assignedTask struct {
	repository.Card
	Project   repository.Ref `json:"project" gorm:"serializer:json"`
	Workspace repository.Ref `json:"workspace" gorm:"serializer:json"`
}

type fields struct {
	Title       pipe.Text          `json:"title" binding:"required,max=200"`
	Description string             `json:"description" binding:"max=50000"`
	Priority    model.TaskPriority `json:"priority" binding:"oneof=none low medium high urgent"`
	DueDate     *string            `json:"dueDate" binding:"omitempty,date"`
}

func editable(task model.Task) fields {
	var due *string
	if task.DueDate != nil {
		day := task.DueDate.Format(time.DateOnly)
		due = &day
	}
	return fields{pipe.Text(task.Title), task.Description, task.Priority, due}
}

type newTask struct {
	fields
	ColumnID *uuid.UUID `json:"columnId"`
}

type edit struct {
	fields
	Version int `json:"version" binding:"required"`
}

type move struct {
	ColumnID uuid.UUID `json:"columnId" binding:"required"`
	Position *float64  `json:"position" binding:"required"`
	Version  int       `json:"version" binding:"required"`
}

type filters struct {
	Search     string             `form:"search" binding:"max=200"`
	ColumnID   *uuid.UUID         `form:"columnId,parser=encoding.TextUnmarshaler"`
	AssigneeID *uuid.UUID         `form:"assigneeId,parser=encoding.TextUnmarshaler"`
	Priority   model.TaskPriority `form:"priority" binding:"omitempty,oneof=none low medium high urgent"`
}

type myFilters struct {
	Completed bool `form:"completed"`
}

type deleted struct {
	ID uuid.UUID `json:"id"`
}
