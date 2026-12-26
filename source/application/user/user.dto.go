package user

import (
	"time"

	"github.com/google/uuid"

	"app/source/dependencies/pipe"
)

type profile struct {
	ID          uuid.UUID `json:"id"`
	Email       string    `json:"email"`
	FullName    string    `json:"fullName"`
	AvatarURL   *string   `json:"avatarUrl"`
	HasPassword bool      `json:"hasPassword"`
	CreatedAt   time.Time `json:"createdAt"`
}

const profileColumns = "id, email, full_name, avatar_url, password_hash <> '' AS has_password, created_at"

type fields struct {
	FullName  pipe.Text `json:"fullName" binding:"required,max=100"`
	AvatarURL *string   `json:"avatarUrl" binding:"omitempty,http_url,max=2000"`
}
