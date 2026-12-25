package role

import (
	"github.com/google/uuid"

	"app/source/dependencies/pipe"
)

type permission struct {
	Key         string `json:"key"`
	Description string `json:"description"`
}

type role struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	IsDefault   bool      `json:"isDefault"`
	Permissions []string  `json:"permissions" gorm:"serializer:json"`
}

type fields struct {
	Name        pipe.Text `json:"name" binding:"required,max=50"`
	Permissions []string  `json:"permissions" binding:"required,unique"`
}
