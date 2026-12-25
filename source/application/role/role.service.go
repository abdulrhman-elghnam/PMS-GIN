package role

import (
	"context"
	"reflect"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"app/source/database/model"
	"app/source/database/repository"
	"app/source/dependencies/exception"
	"app/source/dependencies/pipe"
	"app/source/language"
)

type service struct{ db *gorm.DB }

var descriptions = map[string]language.Message{
	model.PermissionWorkspaceManage: language.PermissionWorkspaceManage,
	model.PermissionMemberManage:    language.PermissionMemberManage,
	model.PermissionTeamManage:      language.PermissionTeamManage,
	model.PermissionProjectCreate:   language.PermissionProjectCreate,
	model.PermissionProjectView:     language.PermissionProjectView,
	model.PermissionProjectManage:   language.PermissionProjectManage,
	model.PermissionTaskCreate:      language.PermissionTaskCreate,
	model.PermissionTaskUpdate:      language.PermissionTaskUpdate,
	model.PermissionTaskDelete:      language.PermissionTaskDelete,
	model.PermissionCommentCreate:   language.PermissionCommentCreate,
}

func (s service) listPermissions(ctx context.Context, preferred language.Language) ([]permission, error) {
	var found []permission
	err := s.db.WithContext(ctx).Model(&model.Permission{}).Order("key").Find(&found).Error
	for i, row := range found {
		if description, known := descriptions[row.Key]; known {
			found[i].Description = description.In(preferred)
		}
	}
	return found, err
}

func (s service) list(ctx context.Context, workspaceID uuid.UUID) ([]role, error) {
	var found []role
	err := roles(s.db.WithContext(ctx), workspaceID).Order("r.is_default DESC, lower(r.name), r.id").Find(&found).Error
	return found, err
}

func (s service) read(ctx context.Context, workspaceID, id uuid.UUID) (role, error) {
	return find(s.db.WithContext(ctx), workspaceID, id)
}

func (s service) create(ctx context.Context, actor model.User, workspaceID uuid.UUID, body fields) (role, error) {
	var created role
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		row := model.Role{WorkspaceID: workspaceID, Name: string(body.Name)}
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
		if err := grant(tx, row.ID, body.Permissions); err != nil {
			return err
		}
		if err := record(tx, actor, workspaceID, row.ID, "role.created", model.Changes{
			"name":        {To: body.Name},
			"permissions": {To: body.Permissions},
		}); err != nil {
			return err
		}
		var err error
		created, err = find(tx, workspaceID, row.ID)
		return err
	})
	return created, err
}

func (s service) edit(ctx context.Context, actor model.User, workspaceID uuid.UUID, current role, edited fields) (role, error) {
	columns, changes := repository.Diff(current.fields(), edited)
	if len(columns) == 0 {
		return current, nil
	}

	var result role
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "NO KEY UPDATE"}).Take(&model.Role{}, "id = ?", current.ID).Error; err != nil {
			return err
		}
		latest, err := find(tx, workspaceID, current.ID)
		if err != nil {
			return err
		}
		if !reflect.DeepEqual(latest, current) {
			return exception.Conflict(language.RoleChanged)
		}

		if _, renamed := columns["Name"]; renamed {
			if err := keepProjectLead(current); err != nil {
				return err
			}
			if err := tx.Model(&model.Role{}).Where("id = ?", current.ID).Update("name", edited.Name).Error; err != nil {
				return err
			}
		}
		if _, regranted := columns["Permissions"]; regranted {
			if err := keepOwnerPowerful(tx, workspaceID, current.ID); err != nil {
				return err
			}
			if err := tx.Delete(&model.RolePermission{}, "role_id = ?", current.ID).Error; err != nil {
				return err
			}
			if err := grant(tx, current.ID, edited.Permissions); err != nil {
				return err
			}
		}
		if err := record(tx, actor, workspaceID, current.ID, "role.updated", changes); err != nil {
			return err
		}
		result, err = find(tx, workspaceID, current.ID)
		return err
	})
	return result, err
}

func (s service) remove(ctx context.Context, actor model.User, workspaceID, id uuid.UUID) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		unwanted, err := find(tx, workspaceID, id)
		if err != nil {
			return err
		}
		if err := keepProjectLead(unwanted); err != nil {
			return err
		}
		err = tx.Delete(&model.WorkspaceInvitation{}, "role_id = ? AND (accepted_at IS NOT NULL OR expires_at <= now())", id).Error
		if err != nil {
			return err
		}
		if err := tx.Delete(&model.Role{}, "id = ?", id).Error; err != nil {
			return err
		}
		return record(tx, actor, workspaceID, id, "role.deleted", model.Changes{"name": {From: unwanted.Name}})
	})
}

func keepProjectLead(r role) error {
	if r.IsDefault && r.Name == model.RoleProjectLead {
		return exception.Conflict(language.RoleRequired)
	}
	return nil
}

func keepOwnerPowerful(tx *gorm.DB, workspaceID, roleID uuid.UUID) error {
	var owners int64
	err := tx.Table("workspaces w").Joins("JOIN workspace_members wm ON wm.workspace_id = w.id AND wm.user_id = w.owner_id").
		Where("w.id = ? AND wm.role_id = ?", workspaceID, roleID).Count(&owners).Error
	if err == nil && owners > 0 {
		return exception.Conflict(language.OwnerRoleLocked)
	}
	return err
}

func grant(tx *gorm.DB, roleID uuid.UUID, permissions []string) error {
	if len(permissions) == 0 {
		return nil
	}
	rows := make([]model.RolePermission, len(permissions))
	for i, permission := range permissions {
		rows[i] = model.RolePermission{RoleID: roleID, PermissionKey: permission}
	}
	return tx.Create(&rows).Error
}

func find(db *gorm.DB, workspaceID, id uuid.UUID) (role, error) {
	var found role
	err := roles(db, workspaceID).Where("r.id = ?", id).Take(&found).Error
	return found, err
}

func roles(db *gorm.DB, workspaceID uuid.UUID) *gorm.DB {
	return db.Table("roles r").
		Select(`r.id, r.name, r.is_default, COALESCE((
			SELECT json_agg(permission ORDER BY permission) FROM role_permissions WHERE role_id = r.id), '[]') AS permissions`).
		Where("r.workspace_id = ?", workspaceID)
}

func (r role) fields() fields { return fields{pipe.Text(r.Name), r.Permissions} }

func record(tx *gorm.DB, actor model.User, workspaceID, id uuid.UUID, action string, changes model.Changes) error {
	return tx.Create(&model.ActivityLog{
		WorkspaceID: workspaceID, ActorID: &actor.ID,
		Action: action, EntityType: "role", EntityID: id, Changes: changes,
	}).Error
}
