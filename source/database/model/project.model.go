package model

import (
	"time"

	"github.com/google/uuid"
)

type Project struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid();uniqueIndex:projects_id_workspace_id_key,priority:1"`
	WorkspaceID    uuid.UUID  `gorm:"type:uuid;not null;uniqueIndex:projects_workspace_id_key_key,priority:1;uniqueIndex:projects_id_workspace_id_key,priority:2"`
	Key            string     `gorm:"not null;uniqueIndex:projects_workspace_id_key_key,priority:2;check:key ~ '^[A-Z][A-Z0-9]{1,9}$'"`
	Name           string     `gorm:"not null"`
	Description    string     `gorm:"not null;default:''"`
	LastTaskNumber int        `gorm:"type:integer;not null;default:0"`
	CreatedBy      *uuid.UUID `gorm:"type:uuid"`
	ArchivedAt     *time.Time
	CreatedAt      time.Time `gorm:"not null;default:now()"`
	UpdatedAt      time.Time `gorm:"not null;default:now()"`

	Workspace *Workspace `gorm:"->;constraint:OnDelete:CASCADE"`
	Creator   *User      `gorm:"->;foreignKey:CreatedBy;constraint:OnDelete:SET NULL"`
}

type ProjectMember struct {
	ProjectID   uuid.UUID `gorm:"type:uuid;primaryKey"`
	WorkspaceID uuid.UUID `gorm:"type:uuid;not null;index:project_members_member_idx,priority:1"`
	UserID      uuid.UUID `gorm:"type:uuid;primaryKey;index:project_members_member_idx,priority:2"`
	RoleID      uuid.UUID `gorm:"type:uuid;not null;index:project_members_role_idx"`

	Project *Project         `gorm:"->;foreignKey:ProjectID,WorkspaceID;references:ID,WorkspaceID;constraint:OnDelete:CASCADE"`
	Member  *WorkspaceMember `gorm:"->;belongsTo;foreignKey:WorkspaceID,UserID;references:WorkspaceID,UserID;constraint:OnDelete:CASCADE"`
	Role    *Role            `gorm:"->;foreignKey:RoleID,WorkspaceID;references:ID,WorkspaceID"`
}

type ProjectTeam struct {
	ProjectID   uuid.UUID `gorm:"type:uuid;primaryKey"`
	WorkspaceID uuid.UUID `gorm:"type:uuid;not null"`
	TeamID      uuid.UUID `gorm:"type:uuid;primaryKey;index:project_teams_team_idx"`
	RoleID      uuid.UUID `gorm:"type:uuid;not null;index:project_teams_role_idx"`

	Project *Project `gorm:"->;foreignKey:ProjectID,WorkspaceID;references:ID,WorkspaceID;constraint:OnDelete:CASCADE"`
	Team    *Team    `gorm:"->;foreignKey:TeamID,WorkspaceID;references:ID,WorkspaceID;constraint:OnDelete:CASCADE"`
	Role    *Role    `gorm:"->;foreignKey:RoleID,WorkspaceID;references:ID,WorkspaceID"`
}
