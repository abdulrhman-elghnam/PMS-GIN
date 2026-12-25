package user

import (
	"time"

	"github.com/google/uuid"

	"app/source/database/model"
	"app/source/dependencies/pipe"
)

type profile struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	FullName  string    `json:"fullName"`
	AvatarURL *string   `json:"avatarUrl"`
	CreatedAt time.Time `json:"createdAt"`
}

func toProfile(user model.User) profile {
	return profile{user.ID, user.Email, user.FullName, user.AvatarURL, user.CreatedAt}
}

type fields struct {
	FullName  pipe.Text `json:"fullName" binding:"required,max=100"`
	AvatarURL *string   `json:"avatarUrl" binding:"omitempty,http_url,max=2000"`
}
