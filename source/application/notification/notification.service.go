package notification

import (
	"context"
	"strconv"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"app/source/database/model"
	"app/source/database/repository"
	"app/source/dependencies/pipe"
)

type service struct{ db *gorm.DB }

func (s service) list(ctx context.Context, userID uuid.UUID, page pipe.Page) (pipe.List[notification], error) {
	before, err := page.Before()
	if err != nil {
		return pipe.List[notification]{}, err
	}
	var found []notification
	err = visible(s.db.WithContext(ctx), userID).
		Select("n.id, n.reason, n.read_at, n.created_at, "+repository.EntryColumns).
		Where("n.id < ?", before).
		Order("n.id DESC").Limit(page.Limit + 1).Find(&found).Error
	return pipe.NewList(found, page.Limit, func(last notification) string {
		return strconv.FormatInt(last.ID, 10)
	}), err
}

func (s service) countUnread(ctx context.Context, userID uuid.UUID) (unread, error) {
	var result unread
	err := visible(s.db.WithContext(ctx), userID).Where("n.read_at IS NULL").Count(&result.Count).Error
	return result, err
}

func (s service) read(ctx context.Context, userID uuid.UUID, id int64) error {
	marked := s.db.WithContext(ctx).Model(&model.Notification{}).Where("id = ? AND recipient_id = ?", id, userID).
		Update("read_at", gorm.Expr("COALESCE(read_at, now())"))
	if marked.Error == nil && marked.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return marked.Error
}

func (s service) readAll(ctx context.Context, userID uuid.UUID) error {
	return s.db.WithContext(ctx).Model(&model.Notification{}).Where("recipient_id = ? AND read_at IS NULL", userID).
		Update("read_at", gorm.Expr("now()")).Error
}

func visible(db *gorm.DB, userID uuid.UUID) *gorm.DB {
	return db.Table("notifications n").
		Joins("JOIN activity_logs a ON a.id = n.activity_id").
		Where("n.recipient_id = ?", userID).
		Where("a.project_id IN "+repository.VisibleProjects, userID)
}
