package main

import (
	"context"

	"gorm.io/gorm"
)

type appService struct{ db *gorm.DB }

func (s appService) pingDatabase(ctx context.Context) error {
	pool, err := s.db.DB()
	if err != nil {
		return err
	}
	return pool.PingContext(ctx)
}
