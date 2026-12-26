package model

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Email         string    `gorm:"type:citext;not null;unique"`
	PasswordHash  string    `gorm:"not null" json:"-"`
	GoogleID      *string   `gorm:"unique" json:"-"`
	FullName      string    `gorm:"not null"`
	AvatarURL     *string
	DeactivatedAt *time.Time
	CreatedAt     time.Time `gorm:"not null;default:now()"`
	UpdatedAt     time.Time `gorm:"not null;default:now()"`
}

func (u User) IsActive() bool { return u.DeactivatedAt == nil }

type RefreshToken struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    uuid.UUID `gorm:"type:uuid;not null;index:refresh_tokens_user_idx"`
	TokenHash []byte    `gorm:"not null;unique" json:"-"`
	ExpiresAt time.Time `gorm:"not null"`
	RevokedAt *time.Time
	CreatedAt time.Time `gorm:"not null;default:now()"`

	User *User `gorm:"->;constraint:OnDelete:CASCADE"`
}
