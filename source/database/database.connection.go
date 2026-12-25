package database

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

func Connect(url string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(url), &gorm.Config{
		NamingStrategy: naming{},
		Logger: slowQueries{logger.NewSlogLogger(slog.Default(), logger.Config{
			LogLevel:      logger.Warn,
			SlowThreshold: 200 * time.Millisecond,
		})},
	})
	if err != nil {
		return nil, fmt.Errorf("connect to database: %w", err)
	}
	return db, nil
}

type slowQueries struct{ logger.Interface }

func (l slowQueries) Trace(ctx context.Context, begin time.Time, query func() (string, int64), _ error) {
	l.Interface.Trace(ctx, begin, query, nil)
}

func (slowQueries) ParamsFilter(_ context.Context, sql string, _ ...any) (string, []any) {
	return sql, nil
}

type naming struct{ schema.NamingStrategy }

func (naming) RelationshipFKName(rel schema.Relationship) string {
	name := rel.Schema.Table
	for _, ref := range rel.References {
		name += "_" + ref.ForeignKey.DBName
	}
	return name + "_fkey"
}

func (naming) UniqueName(table, column string) string { return table + "_" + column + "_key" }

func (naming) CheckerName(table, column string) string { return table + "_" + column + "_check" }
