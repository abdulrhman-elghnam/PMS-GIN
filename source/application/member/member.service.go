package member

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"app/source/database/model"
	"app/source/dependencies/exception"
	"app/source/language"
)

type service struct{ db *gorm.DB }

func (s service) list(ctx context.Context, workspaceID uuid.UUID) ([]member, error) {
	var found []member
	err := members(s.db.WithContext(ctx), workspaceID).Order("lower(u.full_name), u.id").Find(&found).Error
	return found, err
}

func (s service) changeRole(ctx context.Context, actor model.User, workspaceID, userID uuid.UUID, role model.Role) (member, error) {
	var changed member
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		before, err := findButOwner(tx, workspaceID, userID)
		if err != nil || before.Role.ID == role.ID {
			changed = before
			return err
		}
		err = tx.Model(&model.WorkspaceMember{}).Where("workspace_id = ? AND user_id = ?", workspaceID, userID).
			Update("role_id", role.ID).Error
		if err != nil {
			return err
		}
		if err := record(tx, actor, workspaceID, userID, "member.role_changed", model.Changes{
			"member": {From: before.FullName, To: before.FullName},
			"role":   {From: before.Role.Name, To: role.Name},
		}); err != nil {
			return err
		}
		return members(tx, workspaceID).Where("u.id = ?", userID).Take(&changed).Error
	})
	return changed, err
}

func (s service) remove(ctx context.Context, actor model.User, workspaceID, userID uuid.UUID) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		leaving, err := findButOwner(tx, workspaceID, userID)
		if err != nil {
			return err
		}
		if err := tx.Delete(&model.WorkspaceMember{}, "workspace_id = ? AND user_id = ?", workspaceID, userID).Error; err != nil {
			return err
		}
		action := "member.removed"
		if actor.ID == userID {
			action = "member.left"
		}
		return record(tx, actor, workspaceID, userID, action, model.Changes{"member": {From: leaving.FullName}})
	})
}

func findButOwner(tx *gorm.DB, workspaceID, userID uuid.UUID) (member, error) {
	var found member
	if err := tx.Clauses(clause.Locking{Strength: "SHARE"}).Take(&model.Workspace{}, "id = ?", workspaceID).Error; err != nil {
		return found, err
	}
	if err := members(tx, workspaceID).Where("u.id = ?", userID).Take(&found).Error; err != nil {
		return found, err
	}
	if found.IsOwner {
		return found, exception.Conflict(language.PersonIsOwner)
	}
	return found, nil
}

func members(db *gorm.DB, workspaceID uuid.UUID) *gorm.DB {
	return db.Table("workspace_members wm").
		Select(`u.id, u.full_name, u.email, u.avatar_url, wm.joined_at, w.owner_id = u.id AS is_owner,
			json_build_object('id', r.id, 'name', r.name) AS role`).
		Joins("JOIN workspaces w ON w.id = wm.workspace_id").
		Joins("JOIN users u ON u.id = wm.user_id").
		Joins("JOIN roles r ON r.id = wm.role_id").
		Where("wm.workspace_id = ?", workspaceID)
}

func record(tx *gorm.DB, actor model.User, workspaceID, userID uuid.UUID, action string, changes model.Changes) error {
	return tx.Create(&model.ActivityLog{
		WorkspaceID: workspaceID, ActorID: &actor.ID,
		Action: action, EntityType: "member", EntityID: userID, Changes: changes,
	}).Error
}
