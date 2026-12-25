package workspace

import (
	"time"

	"github.com/google/uuid"

	"app/source/database/repository"
	"app/source/dependencies/guard"
	"app/source/dependencies/pipe"
)

type summary struct {
	ID        uuid.UUID      `json:"id"`
	Name      string         `json:"name"`
	Slug      string         `json:"slug"`
	OwnerID   uuid.UUID      `json:"ownerId"`
	Role      repository.Ref `json:"role" gorm:"serializer:json"`
	CreatedAt time.Time      `json:"createdAt"`
}

type details struct {
	summary
	Permissions guard.Permissions `json:"permissions"`
}

type fields struct {
	Name pipe.Text `json:"name" binding:"required,max=100"`
	Slug string    `json:"slug" binding:"required,slug,max=50"`
}

type transfer struct {
	UserID uuid.UUID `json:"userId" binding:"required"`
}
