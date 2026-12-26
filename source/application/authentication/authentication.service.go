package authentication

import (
	"cmp"
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"app/source/database/model"
	"app/source/dependencies/exception"
	shared "app/source/dependencies/service"
	"app/source/language"
)

const sessionLifetime = 30 * 24 * time.Hour

type service struct {
	db           *gorm.DB
	security     shared.Security
	tokens       shared.Tokens
	codes        shared.Codes
	mail         shared.Mail
	google       shared.Google
	clientOrigin string
	debugging    bool
	nobodysHash  string
}

func (s service) register(ctx context.Context, body registration) (session, error) {
	valid, err := s.codes.Use(ctx, forRegistration, string(body.Email), string(body.Code))
	if err != nil {
		return session{}, err
	}
	if !valid {
		return session{}, wrongCode()
	}
	hash, err := s.security.HashPassword(body.Password)
	if err != nil {
		return session{}, err
	}
	user := model.User{Email: string(body.Email), FullName: string(body.FullName), PasswordHash: hash}

	var started session
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&user).Error; err != nil {
			return err
		}
		var err error
		started, err = s.start(tx, user)
		return err
	})
	return started, err
}

func (s service) login(ctx context.Context, body credentials) (session, error) {
	var user model.User
	found := s.db.WithContext(ctx).Limit(1).Find(&user, "email = ?", body.Email)
	if found.Error != nil {
		return session{}, found.Error
	}
	refused := exception.Unauthenticated(language.WrongEmailOrPassword)
	if !s.security.CheckPassword(cmp.Or(user.PasswordHash, s.nobodysHash), body.Password) || user.PasswordHash == "" || !user.IsActive() {
		return session{}, refused
	}

	var started session
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) (err error) {
		started, err = s.start(tx, user)
		return err
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return session{}, refused
	}
	return started, err
}

func (s service) refresh(ctx context.Context, token string) (session, error) {
	var renewed []shared.Session
	err := s.db.WithContext(ctx).Raw(`
		UPDATE refresh_tokens SET expires_at = ?
		FROM users
		WHERE token_hash = ? AND revoked_at IS NULL AND expires_at > now()
			AND users.id = user_id AND users.deactivated_at IS NULL
		RETURNING refresh_tokens.id, user_id`, time.Now().Add(sessionLifetime), s.security.HashToken(token)).Scan(&renewed).Error
	if err != nil {
		return session{}, err
	}
	if len(renewed) == 0 {
		return session{}, exception.Unauthenticated(language.SessionEnded)
	}
	accessToken, err := s.tokens.Issue(renewed[0])
	return session{accessToken, token}, err
}

func (s service) logout(ctx context.Context, token string) error {
	return s.tokens.Revoke(s.db.WithContext(ctx), s.security.HashToken(token))
}

func (s service) changePassword(ctx context.Context, userID uuid.UUID, body passwordChange) (session, error) {
	var started session
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var user model.User
		if err := tx.Clauses(clause.Locking{Strength: "NO KEY UPDATE"}).Take(&user, "id = ?", userID).Error; err != nil {
			return err
		}
		if !s.security.CheckPassword(user.PasswordHash, body.CurrentPassword) {
			wrong := exception.BadRequest(language.WrongCurrentPassword)
			wrong.Fields = map[string]string{"currentPassword": "wrong"}
			return wrong
		}
		var err error
		started, err = s.replacePassword(tx, user, body.NewPassword)
		return err
	})
	return started, err
}

func (s service) resetPassword(ctx context.Context, body passwordReset) (session, error) {
	user, err := s.activeUser(ctx, string(body.Email))
	if err != nil {
		return session{}, err
	}
	valid, err := s.codes.Use(ctx, forPassword, cmp.Or(user.Email, string(body.Email)), string(body.Code))
	if err != nil {
		return session{}, err
	}
	if !valid || user.ID == uuid.Nil {
		return session{}, wrongCode()
	}

	var started session
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) (err error) {
		started, err = s.replacePassword(tx, user, body.NewPassword)
		return err
	})
	return started, err
}

func (s service) replacePassword(tx *gorm.DB, user model.User, password string) (session, error) {
	hash, err := s.security.HashPassword(password)
	if err != nil {
		return session{}, err
	}
	user.PasswordHash = hash
	if err := tx.Model(&user).Update("password_hash", hash).Error; err != nil {
		return session{}, err
	}
	if err := s.tokens.RevokeAll(tx, user.ID); err != nil {
		return session{}, err
	}
	return s.start(tx, user)
}

func (s service) start(tx *gorm.DB, user model.User) (session, error) {
	err := tx.Clauses(clause.Locking{Strength: "SHARE"}).
		Take(&model.User{}, "id = ? AND password_hash = ?", user.ID, user.PasswordHash).Error
	if err != nil {
		return session{}, err
	}
	token, hash := s.security.NewToken()
	created := model.RefreshToken{UserID: user.ID, TokenHash: hash, ExpiresAt: time.Now().Add(sessionLifetime)}
	if err := tx.Create(&created).Error; err != nil {
		return session{}, err
	}
	accessToken, err := s.tokens.Issue(shared.Session{ID: created.ID, UserID: user.ID})
	return session{accessToken, token}, err
}
