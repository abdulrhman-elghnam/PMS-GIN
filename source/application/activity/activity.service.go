package activity

import (
	"context"
	"strconv"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"app/source/database/repository"
	"app/source/dependencies/pipe"
)

type service struct{ db *gorm.DB }

func (s service) list(ctx context.Context, column string, id uuid.UUID, page pipe.Page) (pipe.List[repository.Entry], error) {
	before, err := page.Before()
	if err != nil {
		return pipe.List[repository.Entry]{}, err
	}
	var entries []repository.Entry
	err = s.db.WithContext(ctx).Table("activity_logs a").
		Select("a.id, a.created_at, "+repository.EntryColumns).
		Where(column+" = ? AND a.id < ?", id, before).
		Order("a.id DESC").Limit(page.Limit + 1).Find(&entries).Error
	return pipe.NewList(entries, page.Limit, func(last repository.Entry) string {
		return strconv.FormatInt(last.ID, 10)
	}), err
}
