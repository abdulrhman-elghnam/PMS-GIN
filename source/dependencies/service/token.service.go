package service

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"app/source/database/model"
)

const accessTokenLifetime = 15 * time.Minute

type Tokens struct{ secret []byte }

type Session struct{ ID, UserID uuid.UUID }

type claims struct {
	SessionID uuid.UUID `json:"sid"`
	jwt.RegisteredClaims
}

func NewTokens(secret string) Tokens { return Tokens{[]byte(secret)} }

func (t Tokens) Issue(session Session) (string, error) {
	now := time.Now()
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims{session.ID, jwt.RegisteredClaims{
		Subject:   session.UserID.String(),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(accessTokenLifetime)),
	}}).SignedString(t.secret)
}

func (t Tokens) Validate(token string) (Session, error) {
	var signed claims
	_, err := jwt.ParseWithClaims(token, &signed,
		func(*jwt.Token) (any, error) { return t.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return Session{}, err
	}
	userID, err := uuid.Parse(signed.Subject)
	return Session{signed.SessionID, userID}, err
}

func (t Tokens) Revoke(db *gorm.DB, refreshTokenHash []byte) error {
	return revoke(db.Where("token_hash = ?", refreshTokenHash))
}

func (t Tokens) RevokeAll(db *gorm.DB, userID uuid.UUID) error {
	return revoke(db.Where("user_id = ?", userID))
}

func revoke(sessions *gorm.DB) error {
	return sessions.Model(&model.RefreshToken{}).Where("revoked_at IS NULL").Update("revoked_at", time.Now()).Error
}
