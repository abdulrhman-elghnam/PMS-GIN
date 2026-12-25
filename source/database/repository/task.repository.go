package repository

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"app/source/database/model"
)

type Card struct {
	ID          uuid.UUID          `json:"id"`
	ProjectID   uuid.UUID          `json:"projectId"`
	ColumnID    uuid.UUID          `json:"columnId"`
	Number      int                `json:"number"`
	Key         string             `json:"key"`
	Title       string             `json:"title"`
	Priority    model.TaskPriority `json:"priority"`
	Position    float64            `json:"position"`
	DueDate     *string            `json:"dueDate"`
	Version     int                `json:"version"`
	CompletedAt *time.Time         `json:"completedAt"`
	Assignees   []Person           `json:"assignees" gorm:"serializer:json"`
}

const CardColumns = `tasks.id, tasks.project_id, tasks.column_id, tasks.number, projects.key || '-' || tasks.number AS key,
	tasks.title, tasks.priority, tasks.position, tasks.due_date::text AS due_date, tasks.version, tasks.completed_at,
	COALESCE((SELECT json_agg(` + PersonJSON + ` ORDER BY ta.assigned_at, u.id)
		FROM task_assignees ta JOIN users u ON u.id = ta.user_id WHERE ta.task_id = tasks.id), '[]') AS assignees`

func Cards(db *gorm.DB) *gorm.DB {
	return db.Table("tasks").Select(CardColumns).
		Joins("JOIN projects ON projects.id = tasks.project_id").
		Where("tasks.deleted_at IS NULL")
}
