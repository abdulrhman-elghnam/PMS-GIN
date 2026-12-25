package workspace

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"app/source/database/model"
	"app/source/database/repository"
	"app/source/dependencies/exception"
	"app/source/language"
)

type service struct{ db *gorm.DB }

func (s service) list(ctx context.Context, userID uuid.UUID) ([]summary, error) {
	var found []summary
	err := summaries(s.db.WithContext(ctx), userID).Order("lower(w.name), w.id").Find(&found).Error
	return found, err
}

func (s service) read(ctx context.Context, id, userID uuid.UUID) (summary, error) {
	return find(s.db.WithContext(ctx), id, userID)
}

func (s service) create(ctx context.Context, owner model.User, body fields) (summary, error) {
	var created summary
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		workspace := model.Workspace{Name: string(body.Name), Slug: body.Slug, OwnerID: owner.ID}
		if err := tx.Create(&workspace).Error; err != nil {
			return err
		}
		if err := tx.Exec("SELECT seed_default_roles(?)", workspace.ID).Error; err != nil {
			return err
		}
		var admin model.Role
		if err := tx.Take(&admin, "workspace_id = ? AND name = ?", workspace.ID, model.RoleAdmin).Error; err != nil {
			return err
		}
		if err := tx.Create(&model.WorkspaceMember{WorkspaceID: workspace.ID, UserID: owner.ID, RoleID: admin.ID}).Error; err != nil {
			return err
		}
		if err := record(tx, owner, workspace.ID, "workspace.created", model.Changes{"name": {To: workspace.Name}}); err != nil {
			return err
		}
		var err error
		created, err = find(tx, workspace.ID, owner.ID)
		return err
	})
	return created, err
}

func (s service) edit(ctx context.Context, actor model.User, id uuid.UUID, current, edited fields) (summary, error) {
	var result summary
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if columns, changes := repository.Diff(current, edited); len(columns) > 0 {
			if err := tx.Model(&model.Workspace{}).Where("id = ?", id).Updates(columns).Error; err != nil {
				return err
			}
			if err := record(tx, actor, id, "workspace.updated", changes); err != nil {
				return err
			}
		}
		var err error
		result, err = find(tx, id, actor.ID)
		return err
	})
	return result, err
}

func (s service) remove(ctx context.Context, id uuid.UUID) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := repository.DeleteProjects(tx, "workspace_id = ?", id); err != nil {
			return err
		}
		return tx.Delete(&model.Workspace{}, "id = ?", id).Error
	})
}

func (s service) transfer(ctx context.Context, owner model.User, id, userID uuid.UUID) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var workspace model.Workspace
		if err := tx.Clauses(clause.Locking{Strength: "NO KEY UPDATE"}).Take(&workspace, "id = ?", id).Error; err != nil {
			return err
		}
		if workspace.OwnerID != owner.ID {
			return exception.Forbidden(language.NoLongerOwner)
		}
		next, err := repository.Member(tx, id, userID)
		if err != nil || next.ID == owner.ID {
			return err
		}
		err = tx.Exec(`
			UPDATE workspace_members SET role_id = (
				SELECT role_id FROM workspace_members WHERE workspace_id = ? AND user_id = ?)
			WHERE workspace_id = ? AND user_id = ?`, id, owner.ID, id, next.ID).Error
		if err != nil {
			return err
		}
		if err := tx.Model(&workspace).Update("owner_id", next.ID).Error; err != nil {
			return err
		}
		return record(tx, owner, id, "workspace.transferred", model.Changes{"owner": {From: owner.FullName, To: next.FullName}})
	})
}

func find(db *gorm.DB, id, userID uuid.UUID) (summary, error) {
	var found summary
	err := summaries(db, userID).Where("w.id = ?", id).Take(&found).Error
	return found, err
}

func summaries(db *gorm.DB, userID uuid.UUID) *gorm.DB {
	return db.Table("workspaces w").
		Select("w.id, w.name, w.slug, w.owner_id, w.created_at, json_build_object('id', r.id, 'name', r.name) AS role").
		Joins("JOIN workspace_members wm ON wm.workspace_id = w.id").
		Joins("JOIN roles r ON r.id = wm.role_id").
		Where("wm.user_id = ?", userID)
}

func record(tx *gorm.DB, actor model.User, id uuid.UUID, action string, changes model.Changes) error {
	return tx.Create(&model.ActivityLog{
		WorkspaceID: id, ActorID: &actor.ID,
		Action: action, EntityType: "workspace", EntityID: id, Changes: changes,
	}).Error
}
