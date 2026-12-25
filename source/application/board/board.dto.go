package board

import (
	"github.com/google/uuid"

	"app/source/database/model"
	"app/source/database/repository"
	"app/source/dependencies/pipe"
)

type board struct {
	Columns []columnWithTasks `json:"columns"`
}

type columnWithTasks struct {
	column
	Tasks []repository.Card `json:"tasks"`
}

type column struct {
	ID        uuid.UUID            `json:"id"`
	ProjectID uuid.UUID            `json:"projectId"`
	Name      string               `json:"name"`
	Category  model.ColumnCategory `json:"category"`
	Position  float64              `json:"position"`
	WIPLimit  *int                 `json:"wipLimit"`
}

func toColumn(c model.BoardColumn) column {
	return column{c.ID, c.ProjectID, c.Name, c.Category, c.Position, c.WIPLimit}
}

type newColumn struct {
	Name     pipe.Text            `json:"name" binding:"required,max=50"`
	Category model.ColumnCategory `json:"category" binding:"required,oneof=todo in_progress done"`
	WIPLimit *int                 `json:"wipLimit" binding:"omitempty,min=1,max=1000"`
}

type fields struct {
	Name     pipe.Text `json:"name" binding:"required,max=50"`
	Position float64   `json:"position"`
	WIPLimit *int      `json:"wipLimit" binding:"omitempty,min=1,max=1000"`
}

type removal struct {
	MoveTasksTo uuid.UUID `form:"moveTasksTo,parser=encoding.TextUnmarshaler" binding:"required"`
}

type deleted struct {
	ID uuid.UUID `json:"id"`
}
