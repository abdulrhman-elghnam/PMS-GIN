package member

import (
	"time"

	"github.com/google/uuid"

	"app/source/database/repository"
)

type member struct {
	ID        uuid.UUID      `json:"id"`
	FullName  string         `json:"fullName"`
	Email     string         `json:"email"`
	AvatarURL *string        `json:"avatarUrl"`
	Role      repository.Ref `json:"role" gorm:"serializer:json"`
	IsOwner   bool           `json:"isOwner"`
	JoinedAt  time.Time      `json:"joinedAt"`
}

type roleChange struct {
	RoleID uuid.UUID `json:"roleId" binding:"required"`
}
