package invitation

import (
	"time"

	"github.com/google/uuid"

	"app/source/database/repository"
	"app/source/dependencies/pipe"
)

type invitation struct {
	ID        uuid.UUID          `json:"id"`
	Email     string             `json:"email"`
	Role      repository.Ref     `json:"role" gorm:"serializer:json"`
	InvitedBy *repository.Person `json:"invitedBy" gorm:"serializer:json"`
	ExpiresAt time.Time          `json:"expiresAt"`
	CreatedAt time.Time          `json:"createdAt"`
}

type sent struct {
	invitation
	Token   string `json:"token"`
	Emailed bool   `json:"emailed"`
}

type newInvitation struct {
	Email  pipe.Text `json:"email" binding:"required,email,max=254"`
	RoleID uuid.UUID `json:"roleId" binding:"required"`
}

type acceptance struct {
	Token string `json:"token" binding:"required"`
}

type accepted struct {
	WorkspaceID uuid.UUID `json:"workspaceId"`
}
