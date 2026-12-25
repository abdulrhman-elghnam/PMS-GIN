package guard

import (
	"slices"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"app/source/database/model"
	"app/source/dependencies/exception"
	"app/source/dependencies/pipe"
	"app/source/language"
)

const Membership = ""

type Permissions []string

func (p Permissions) Has(permission string) bool {
	return permission == Membership || slices.Contains(p, permission)
}

func (g Guard) WorkspacePermission(permission string) gin.HandlerFunc {
	return check(func(c *gin.Context) error {
		id, err := pipe.UUID(c, "workspaceId")
		if err != nil {
			return err
		}
		return g.enterWorkspace(c, id, permission)
	})
}

func (g Guard) WorkspaceOwner(c *gin.Context) {
	g.WorkspacePermission(Membership)(c)
	if !c.IsAborted() && Current[model.Workspace](c).OwnerID != Current[model.User](c).ID {
		exception.Fail(c, exception.Forbidden(language.WorkspaceOwnerOnly))
	}
}

func (g Guard) TeamPermission(permission string) gin.HandlerFunc {
	return check(func(c *gin.Context) error {
		team, err := load[model.Team](g, c, "teamId")
		if err != nil {
			return err
		}
		return g.enterWorkspace(c, team.WorkspaceID, permission)
	})
}

func (g Guard) ProjectPermission(permission string) gin.HandlerFunc {
	return check(func(c *gin.Context) error {
		id, err := pipe.UUID(c, "projectId")
		if err != nil {
			return err
		}
		return g.enterProject(c, id, permission)
	})
}

func (g Guard) ColumnPermission(permission string) gin.HandlerFunc {
	return check(func(c *gin.Context) error {
		column, err := load[model.BoardColumn](g, c, "columnId")
		if err != nil {
			return err
		}
		return g.enterProject(c, column.ProjectID, permission)
	})
}

func (g Guard) TaskPermission(permission string) gin.HandlerFunc {
	return check(func(c *gin.Context) error {
		task, err := load[model.Task](g, c, "taskId")
		if err != nil {
			return err
		}
		return g.enterProject(c, task.ProjectID, permission)
	})
}

func (g Guard) CommentPermission(permission string) gin.HandlerFunc {
	return check(func(c *gin.Context) error {
		comment, err := load[model.TaskComment](g, c, "commentId")
		if err != nil {
			return err
		}
		task, err := find[model.Task](g, c, comment.TaskID)
		if err != nil {
			return err
		}
		return g.enterProject(c, task.ProjectID, permission)
	})
}

func (g Guard) RoleToGive(c *gin.Context, workspaceID, roleID uuid.UUID) (model.Role, error) {
	db := g.db.WithContext(c.Request.Context())

	var role model.Role
	found := db.Limit(1).Find(&role, "id = ? AND workspace_id = ?", roleID, workspaceID)
	if found.Error != nil {
		return role, found.Error
	}
	if found.RowsAffected == 0 {
		return role, exception.NotFound(language.RoleNotFound)
	}
	permissions, err := rolePermissions(db, role.ID)
	if err != nil {
		return role, err
	}
	return role, MayGive(c, permissions)
}

func MayGive(c *gin.Context, permissions []string) error {
	own := Current[Permissions](c)
	for _, permission := range permissions {
		if !own.Has(permission) {
			return exception.Forbidden(language.GiverLacksPermission.With(permission))
		}
	}
	return nil
}

func (g Guard) enterWorkspace(c *gin.Context, id uuid.UUID, permission string) error {
	db := g.db.WithContext(c.Request.Context())

	var member model.WorkspaceMember
	if err := db.Take(&member, "workspace_id = ? AND user_id = ?", id, Current[model.User](c).ID).Error; err != nil {
		return err
	}
	if _, err := find[model.Workspace](g, c, id); err != nil {
		return err
	}
	permissions, err := rolePermissions(db, member.RoleID)
	if err != nil {
		return err
	}
	return allow(c, permissions, permission)
}

func (g Guard) enterProject(c *gin.Context, id uuid.UUID, permission string) error {
	var permissions Permissions
	err := g.db.WithContext(c.Request.Context()).Model(&model.ProjectPermission{}).
		Where("project_id = ? AND user_id = ?", id, Current[model.User](c).ID).
		Distinct().Order("permission").Pluck("permission", &permissions).Error
	if err != nil {
		return err
	}
	if !permissions.Has(model.PermissionProjectView) {
		return gorm.ErrRecordNotFound
	}
	if _, err := find[model.Project](g, c, id); err != nil {
		return err
	}
	return allow(c, permissions, permission)
}

func rolePermissions(db *gorm.DB, roleID uuid.UUID) (Permissions, error) {
	var permissions Permissions
	err := db.Model(&model.RolePermission{}).Where("role_id = ?", roleID).
		Order("permission").Pluck("permission", &permissions).Error
	return permissions, err
}

func allow(c *gin.Context, permissions Permissions, needed string) error {
	keep(c, permissions)
	if !permissions.Has(needed) {
		return exception.Forbidden(language.NotAllowed)
	}
	return nil
}

func load[T any](g Guard, c *gin.Context, parameter string) (T, error) {
	id, err := pipe.UUID(c, parameter)
	if err != nil {
		return *new(T), err
	}
	return find[T](g, c, id)
}

func find[T any](g Guard, c *gin.Context, id uuid.UUID) (T, error) {
	var row T
	if err := g.db.WithContext(c.Request.Context()).Take(&row, "id = ?", id).Error; err != nil {
		return row, err
	}
	keep(c, row)
	return row, nil
}

func check(test func(*gin.Context) error) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := test(c); err != nil {
			exception.Fail(c, err)
		}
	}
}
