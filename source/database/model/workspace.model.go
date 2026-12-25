package model

import (
	"time"

	"github.com/google/uuid"
)

type Workspace struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Name      string    `gorm:"not null"`
	Slug      string    `gorm:"not null;unique;check:slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'"`
	OwnerID   uuid.UUID `gorm:"type:uuid;not null;index:workspaces_owner_idx"`
	CreatedAt time.Time `gorm:"not null;default:now()"`
	UpdatedAt time.Time `gorm:"not null;default:now()"`

	Owner *User `gorm:"->"`
}

type WorkspaceMember struct {
	WorkspaceID uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID      uuid.UUID `gorm:"type:uuid;primaryKey;index:workspace_members_user_idx"`
	RoleID      uuid.UUID `gorm:"type:uuid;not null;index:workspace_members_role_idx"`
	JoinedAt    time.Time `gorm:"not null;default:now()"`

	Workspace *Workspace `gorm:"->;constraint:OnDelete:CASCADE"`
	User      *User      `gorm:"->;constraint:OnDelete:CASCADE"`
	Role      *Role      `gorm:"->;foreignKey:RoleID,WorkspaceID;references:ID,WorkspaceID"`
}

type WorkspaceInvitation struct {
	ID          uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	WorkspaceID uuid.UUID  `gorm:"type:uuid;not null;uniqueIndex:workspace_invitations_open_idx,priority:1,where:accepted_at IS NULL"`
	Email       string     `gorm:"type:citext;not null;uniqueIndex:workspace_invitations_open_idx,priority:2"`
	RoleID      uuid.UUID  `gorm:"type:uuid;not null"`
	TokenHash   []byte     `gorm:"not null;unique" json:"-"`
	InvitedBy   *uuid.UUID `gorm:"type:uuid"`
	ExpiresAt   time.Time  `gorm:"not null"`
	AcceptedAt  *time.Time
	CreatedAt   time.Time `gorm:"not null;default:now()"`

	Workspace *Workspace `gorm:"->;constraint:OnDelete:CASCADE"`
	Role      *Role      `gorm:"->;foreignKey:RoleID,WorkspaceID;references:ID,WorkspaceID"`
	Inviter   *User      `gorm:"->;foreignKey:InvitedBy;constraint:OnDelete:SET NULL"`
}

func (i WorkspaceInvitation) IsOpen(now time.Time) bool {
	return i.AcceptedAt == nil && now.Before(i.ExpiresAt)
}
