package model

import (
	"time"

	"github.com/google/uuid"
)

const (
	PermissionWorkspaceManage = "workspace.manage"
	PermissionMemberManage    = "member.manage"
	PermissionTeamManage      = "team.manage"
	PermissionProjectCreate   = "project.create"
	PermissionProjectView     = "project.view"
	PermissionProjectManage   = "project.manage"
	PermissionTaskCreate      = "task.create"
	PermissionTaskUpdate      = "task.update"
	PermissionTaskDelete      = "task.delete"
	PermissionCommentCreate   = "comment.create"
)

const (
	RoleAdmin       = "Admin"
	RoleProjectLead = "Project Lead"
)

type Permission struct {
	Key         string `gorm:"primaryKey"`
	Description string `gorm:"not null"`
}

type Role struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid();uniqueIndex:roles_id_workspace_id_key,priority:1"`
	WorkspaceID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:roles_workspace_id_name_key,priority:1;uniqueIndex:roles_id_workspace_id_key,priority:2"`
	Name        string    `gorm:"not null;uniqueIndex:roles_workspace_id_name_key,priority:2"`
	IsDefault   bool      `gorm:"not null;default:false"`
	CreatedAt   time.Time `gorm:"not null;default:now()"`

	Workspace *Workspace `gorm:"->;constraint:OnDelete:CASCADE"`
}

type RolePermission struct {
	RoleID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	PermissionKey string    `gorm:"column:permission;primaryKey"`

	Role       *Role       `gorm:"->;constraint:OnDelete:CASCADE"`
	Permission *Permission `gorm:"->;constraint:OnDelete:CASCADE"`
}

type ProjectPermission struct {
	ProjectID  uuid.UUID
	UserID     uuid.UUID
	Permission string
}
