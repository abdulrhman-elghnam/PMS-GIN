package model

import (
	"time"

	"github.com/google/uuid"
)

type ActivityLog struct {
	ID          int64      `gorm:"primaryKey;generated:identity always;index:activity_logs_workspace_idx,priority:2,sort:desc;index:activity_logs_project_idx,priority:2,sort:desc;index:activity_logs_task_idx,priority:2,sort:desc"`
	WorkspaceID uuid.UUID  `gorm:"type:uuid;not null;index:activity_logs_workspace_idx,priority:1"`
	ProjectID   *uuid.UUID `gorm:"type:uuid;index:activity_logs_project_idx,priority:1,where:project_id IS NOT NULL"`
	TaskID      *uuid.UUID `gorm:"type:uuid;index:activity_logs_task_idx,priority:1,where:task_id IS NOT NULL"`
	ActorID     *uuid.UUID `gorm:"type:uuid"`
	Action      string     `gorm:"not null"`
	EntityType  string     `gorm:"not null"`
	EntityID    uuid.UUID  `gorm:"type:uuid;not null"`
	Changes     Changes    `gorm:"type:jsonb;serializer:json;not null;default:'{}'"`
	CreatedAt   time.Time  `gorm:"not null;default:now()"`

	Workspace *Workspace `gorm:"->;constraint:OnDelete:CASCADE"`
	Actor     *User      `gorm:"->;constraint:OnDelete:SET NULL"`
}

type Changes map[string]Change

type Change struct {
	From any `json:"from"`
	To   any `json:"to"`
}
