package user

import (
	"context"
	"log/slog"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"app/source/database/model"
	"app/source/database/repository"
	shared "app/source/dependencies/service"
)

type service struct {
	db           *gorm.DB
	files        shared.Folder
	filesAddress string
}

func (s service) read(ctx context.Context, userID uuid.UUID) (profile, error) {
	return readProfile(s.db.WithContext(ctx), userID)
}

func (s service) edit(ctx context.Context, userID uuid.UUID, current, edited fields) (profile, error) {
	columns, _ := repository.Diff(current, edited)
	return s.save(ctx, userID, columns)
}

func (s service) changeAvatar(ctx context.Context, userID uuid.UUID, file []byte) (profile, error) {
	picture, err := drawAvatar(file)
	if err != nil {
		return profile{}, err
	}
	name, err := s.files.Save(userID.String(), ".jpg", picture)
	if err != nil {
		return profile{}, err
	}
	saved, err := s.save(ctx, userID, map[string]any{"AvatarURL": s.filesAddress + name})
	if err != nil {
		s.deleteAvatar(ctx, name)
	}
	return saved, err
}

func (s service) save(ctx context.Context, userID uuid.UUID, columns map[string]any) (profile, error) {
	var before model.User
	var after profile
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		locked := tx.Clauses(clause.Locking{Strength: "NO KEY UPDATE"}).Omit("PasswordHash")
		if err := locked.Take(&before, "id = ?", userID).Error; err != nil {
			return err
		}
		if len(columns) > 0 {
			if err := tx.Model(&model.User{}).Where("id = ?", userID).Updates(columns).Error; err != nil {
				return err
			}
		}
		var err error
		after, err = readProfile(tx, userID)
		return err
	})
	if err != nil {
		return profile{}, err
	}
	if name, uploaded := s.uploadedAvatar(before); uploaded && (after.AvatarURL == nil || *after.AvatarURL != *before.AvatarURL) {
		s.deleteAvatar(ctx, name)
	}
	return after, nil
}

func readProfile(db *gorm.DB, userID uuid.UUID) (profile, error) {
	var found profile
	err := db.Model(&model.User{}).Select(profileColumns).Take(&found, "id = ?", userID).Error
	return found, err
}

func (s service) uploadedAvatar(user model.User) (name string, uploaded bool) {
	if user.AvatarURL == nil {
		return "", false
	}
	name, uploaded = strings.CutPrefix(*user.AvatarURL, s.filesAddress)
	return name, uploaded && strings.HasPrefix(name, user.ID.String()+"-")
}

func (s service) deleteAvatar(ctx context.Context, name string) {
	if err := s.files.Delete(name); err != nil {
		slog.WarnContext(ctx, "avatar not deleted", "name", name, "error", err)
	}
}
