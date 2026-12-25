package project

import (
	"time"

	"github.com/google/uuid"

	"app/source/database/model"
	"app/source/database/repository"
	"app/source/dependencies/guard"
	"app/source/dependencies/pipe"
)

type summary struct {
	ID          uuid.UUID  `json:"id"`
	WorkspaceID uuid.UUID  `json:"workspaceId"`
	Key         string     `json:"key"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	ArchivedAt  *time.Time `json:"archivedAt"`
	CreatedAt   time.Time  `json:"createdAt"`
}

func toSummary(p model.Project) summary {
	return summary{p.ID, p.WorkspaceID, p.Key, p.Name, p.Description, p.ArchivedAt, p.CreatedAt}
}

type details struct {
	summary
	Permissions guard.Permissions `json:"permissions"`
}

type newProject struct {
	Key         string    `json:"key" binding:"required,projectkey"`
	Name        pipe.Text `json:"name" binding:"required,max=100"`
	Description string    `json:"description" binding:"max=10000"`
}

type fields struct {
	Key         string    `json:"key" binding:"required,projectkey"`
	Name        pipe.Text `json:"name" binding:"required,max=100"`
	Description string    `json:"description" binding:"max=10000"`
	Archived    bool      `json:"archived"`
}

type access struct {
	People []person `json:"people"`
	Teams  []team   `json:"teams"`
}

type person struct {
	repository.Person
	Roles []givenRole `json:"roles" gorm:"serializer:json"`
}

type givenRole struct {
	repository.Ref
	Source string     `json:"source"`
	TeamID *uuid.UUID `json:"teamId"`
}

type team struct {
	repository.Ref
	Role repository.Ref `json:"role" gorm:"serializer:json"`
}

type roleChange struct {
	RoleID uuid.UUID `json:"roleId" binding:"required"`
}

type deleted struct {
	ID uuid.UUID `json:"id"`
}
