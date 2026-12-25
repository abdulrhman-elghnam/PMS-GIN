package model

import (
	"time"

	"github.com/google/uuid"
)

type Team struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid();uniqueIndex:teams_id_workspace_id_key,priority:1"`
	WorkspaceID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:teams_workspace_id_name_key,priority:1;uniqueIndex:teams_id_workspace_id_key,priority:2"`
	Name        string    `gorm:"not null;uniqueIndex:teams_workspace_id_name_key,priority:2"`
	CreatedAt   time.Time `gorm:"not null;default:now()"`

	Workspace *Workspace `gorm:"->;constraint:OnDelete:CASCADE"`
}

type TeamMember struct {
	TeamID      uuid.UUID `gorm:"type:uuid;primaryKey"`
	WorkspaceID uuid.UUID `gorm:"type:uuid;not null;index:team_members_member_idx,priority:1"`
	UserID      uuid.UUID `gorm:"type:uuid;primaryKey;index:team_members_member_idx,priority:2"`
	AddedAt     time.Time `gorm:"not null;default:now()"`

	Team   *Team            `gorm:"->;foreignKey:TeamID,WorkspaceID;references:ID,WorkspaceID;constraint:OnDelete:CASCADE"`
	Member *WorkspaceMember `gorm:"->;belongsTo;foreignKey:WorkspaceID,UserID;references:WorkspaceID,UserID;constraint:OnDelete:CASCADE"`
}
