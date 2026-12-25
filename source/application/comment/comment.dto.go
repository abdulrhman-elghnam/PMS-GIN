package comment

import (
	"time"

	"github.com/google/uuid"

	"app/source/database/repository"
	"app/source/dependencies/pipe"
)

type comment struct {
	ID        uuid.UUID          `json:"id"`
	TaskID    uuid.UUID          `json:"taskId"`
	Body      string             `json:"body"`
	Author    *repository.Person `json:"author" gorm:"serializer:json"`
	CreatedAt time.Time          `json:"createdAt"`
	EditedAt  *time.Time         `json:"editedAt"`
}

type newComment struct {
	Body     pipe.Text   `json:"body" binding:"required,max=10000"`
	Mentions []uuid.UUID `json:"mentions" binding:"max=50"`
}

type fields struct {
	Body pipe.Text `json:"body" binding:"required,max=10000"`
}

type deleted struct {
	ID     uuid.UUID `json:"id"`
	TaskID uuid.UUID `json:"taskId"`
}
