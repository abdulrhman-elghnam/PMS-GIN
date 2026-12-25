package team

import (
	"time"

	"github.com/google/uuid"

	"app/source/database/repository"
	"app/source/dependencies/pipe"
)

type summary struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	MemberCount int       `json:"memberCount"`
	CreatedAt   time.Time `json:"createdAt"`
}

type details struct {
	ID          uuid.UUID           `json:"id"`
	WorkspaceID uuid.UUID           `json:"workspaceId"`
	Name        string              `json:"name"`
	Members     []repository.Person `json:"members" gorm:"serializer:json"`
	CreatedAt   time.Time           `json:"createdAt"`
}

type fields struct {
	Name pipe.Text `json:"name" binding:"required,max=100"`
}
