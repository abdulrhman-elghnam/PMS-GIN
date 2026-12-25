package repository

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"app/source/database/model"
)

func DeleteProjects(tx *gorm.DB, condition string, id uuid.UUID) error {
	var ids []uuid.UUID
	err := tx.Model(&model.Project{}).Clauses(clause.Locking{Strength: "UPDATE"}).Where(condition, id).Pluck("id", &ids).Error
	if err != nil {
		return err
	}
	if err := tx.Unscoped().Delete(&model.Task{}, "project_id IN ?", ids).Error; err != nil {
		return err
	}
	return tx.Delete(&model.Project{}, "id IN ?", ids).Error
}
