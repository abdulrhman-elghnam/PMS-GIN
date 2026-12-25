package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ColumnCategory string

const (
	CategoryTodo       ColumnCategory = "todo"
	CategoryInProgress ColumnCategory = "in_progress"
	CategoryDone       ColumnCategory = "done"
)

type TaskPriority string

const (
	PriorityNone   TaskPriority = "none"
	PriorityLow    TaskPriority = "low"
	PriorityMedium TaskPriority = "medium"
	PriorityHigh   TaskPriority = "high"
	PriorityUrgent TaskPriority = "urgent"
)

type BoardColumn struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid();uniqueIndex:board_columns_id_project_id_key,priority:1"`
	ProjectID uuid.UUID      `gorm:"type:uuid;not null;uniqueIndex:board_columns_project_id_name_key,priority:1;uniqueIndex:board_columns_id_project_id_key,priority:2"`
	Name      string         `gorm:"not null;uniqueIndex:board_columns_project_id_name_key,priority:2"`
	Category  ColumnCategory `gorm:"type:column_category;not null"`
	Position  float64        `gorm:"type:double precision;not null"`
	WIPLimit  *int           `gorm:"column:wip_limit;type:integer;check:wip_limit > 0"`

	Project *Project `gorm:"->;constraint:OnDelete:CASCADE"`
}

type Task struct {
	ID          uuid.UUID    `gorm:"type:uuid;primaryKey;default:gen_random_uuid();uniqueIndex:tasks_id_workspace_id_key,priority:1"`
	WorkspaceID uuid.UUID    `gorm:"type:uuid;not null;uniqueIndex:tasks_id_workspace_id_key,priority:2"`
	ProjectID   uuid.UUID    `gorm:"type:uuid;not null;uniqueIndex:tasks_project_id_number_key,priority:1"`
	ColumnID    uuid.UUID    `gorm:"type:uuid;not null;index:tasks_column_idx;index:tasks_board_idx,priority:1,where:deleted_at IS NULL"`
	Number      int          `gorm:"type:integer;not null;uniqueIndex:tasks_project_id_number_key,priority:2"`
	Title       string       `gorm:"not null;check:title <> ''"`
	Description string       `gorm:"not null;default:''"`
	Priority    TaskPriority `gorm:"type:task_priority;not null;default:'none'"`
	Position    float64      `gorm:"type:double precision;not null;index:tasks_board_idx,priority:2"`
	DueDate     *time.Time   `gorm:"type:date;index:tasks_due_idx,where:deleted_at IS NULL AND completed_at IS NULL"`
	CreatedBy   *uuid.UUID   `gorm:"type:uuid"`
	Version     int          `gorm:"type:integer;not null;default:1"`
	CompletedAt *time.Time
	DeletedAt   gorm.DeletedAt
	CreatedAt   time.Time `gorm:"not null;default:now()"`
	UpdatedAt   time.Time `gorm:"not null;default:now()"`

	Project *Project     `gorm:"->;foreignKey:ProjectID,WorkspaceID;references:ID,WorkspaceID;constraint:OnDelete:CASCADE"`
	Column  *BoardColumn `gorm:"->;foreignKey:ColumnID,ProjectID;references:ID,ProjectID"`
	Creator *User        `gorm:"->;foreignKey:CreatedBy;constraint:OnDelete:SET NULL"`
}

type TaskAssignee struct {
	TaskID      uuid.UUID `gorm:"type:uuid;primaryKey"`
	WorkspaceID uuid.UUID `gorm:"type:uuid;not null;index:task_assignees_member_idx,priority:1"`
	UserID      uuid.UUID `gorm:"type:uuid;primaryKey;index:task_assignees_member_idx,priority:2"`
	AssignedAt  time.Time `gorm:"not null;default:now()"`

	Task   *Task            `gorm:"->;foreignKey:TaskID,WorkspaceID;references:ID,WorkspaceID;constraint:OnDelete:CASCADE"`
	Member *WorkspaceMember `gorm:"->;belongsTo;foreignKey:WorkspaceID,UserID;references:WorkspaceID,UserID;constraint:OnDelete:CASCADE"`
}

type TaskComment struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TaskID    uuid.UUID  `gorm:"type:uuid;not null;index:task_comments_task_idx,priority:1"`
	AuthorID  *uuid.UUID `gorm:"type:uuid"`
	Body      string     `gorm:"not null;check:body <> ''"`
	CreatedAt time.Time  `gorm:"not null;default:now();index:task_comments_task_idx,priority:2"`
	EditedAt  *time.Time

	Task   *Task `gorm:"->;constraint:OnDelete:CASCADE"`
	Author *User `gorm:"->;constraint:OnDelete:SET NULL"`
}
