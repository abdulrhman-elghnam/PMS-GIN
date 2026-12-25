package database

import (
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"app/source/database/model"
	"app/source/language/english"
)

func Migrate(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(createExtension).Error; err != nil {
			return fmt.Errorf("create citext extension: %w", err)
		}
		if err := tx.Exec(createEnums).Error; err != nil {
			return fmt.Errorf("create enum types: %w", err)
		}

		if err := tx.AutoMigrate(
			&model.User{},
			&model.RefreshToken{},
			&model.Workspace{},
			&model.Permission{},
			&model.Role{},
			&model.RolePermission{},
			&model.WorkspaceMember{},
			&model.WorkspaceInvitation{},
			&model.Team{},
			&model.TeamMember{},
			&model.Project{},
			&model.ProjectMember{},
			&model.ProjectTeam{},
			&model.BoardColumn{},
			&model.Task{},
			&model.TaskAssignee{},
			&model.TaskComment{},
			&model.ActivityLog{},
			&model.Notification{},
		); err != nil {
			return fmt.Errorf("create tables: %w", err)
		}

		if err := tx.Exec(createProjectPermissions).Error; err != nil {
			return fmt.Errorf("create project_permissions view: %w", err)
		}
		if err := tx.Exec(createSeedDefaultRoles).Error; err != nil {
			return fmt.Errorf("create seed_default_roles function: %w", err)
		}
		if err := seedPermissions(tx); err != nil {
			return fmt.Errorf("seed permissions: %w", err)
		}
		return nil
	})
}

const createExtension = `CREATE EXTENSION IF NOT EXISTS citext`

const createEnums = `
DO $$
BEGIN
    IF to_regtype('task_priority') IS NULL THEN
        CREATE TYPE task_priority AS ENUM ('none', 'low', 'medium', 'high', 'urgent');
    END IF;
    IF to_regtype('column_category') IS NULL THEN
        CREATE TYPE column_category AS ENUM ('todo', 'in_progress', 'done');
    END IF;
    IF to_regtype('notification_reason') IS NULL THEN
        CREATE TYPE notification_reason AS ENUM ('assigned', 'mentioned', 'commented', 'status_changed', 'due_soon');
    END IF;
END
$$`

const createProjectPermissions = `
CREATE OR REPLACE VIEW project_permissions AS
SELECT g.project_id, g.user_id, rp.permission
FROM (
    SELECT p.id AS project_id, wm.user_id, wm.role_id
    FROM projects p JOIN workspace_members wm ON wm.workspace_id = p.workspace_id
    UNION ALL
    SELECT project_id, user_id, role_id FROM project_members
    UNION ALL
    SELECT pt.project_id, tm.user_id, pt.role_id
    FROM project_teams pt JOIN team_members tm ON tm.team_id = pt.team_id
) g
JOIN role_permissions rp ON rp.role_id = g.role_id`

const createSeedDefaultRoles = `
CREATE OR REPLACE FUNCTION seed_default_roles(ws uuid) RETURNS void LANGUAGE sql AS $$
    INSERT INTO roles (workspace_id, name, is_default)
    SELECT ws, n, true
    FROM unnest(ARRAY['Admin', 'Member', 'Project Lead', 'Contributor', 'Viewer']) AS n;

    INSERT INTO role_permissions (role_id, permission)
    SELECT r.id, p.key
    FROM roles r
    JOIN permissions p ON
           r.name = 'Admin'
        OR (r.name = 'Member'       AND p.key = 'project.create')
        OR (r.name = 'Project Lead' AND p.key IN ('project.view', 'project.manage', 'task.create',
                                                  'task.update', 'task.delete', 'comment.create'))
        OR (r.name = 'Contributor'  AND p.key IN ('project.view', 'task.create', 'task.update',
                                                  'comment.create'))
        OR (r.name = 'Viewer'       AND p.key = 'project.view')
    WHERE r.workspace_id = ws AND r.is_default;
$$`

func seedPermissions(tx *gorm.DB) error {
	return tx.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "key"}},
		DoUpdates: clause.AssignmentColumns([]string{"description"}),
	}).Create(&[]model.Permission{
		{Key: model.PermissionWorkspaceManage, Description: english.PermissionWorkspaceManage},
		{Key: model.PermissionMemberManage, Description: english.PermissionMemberManage},
		{Key: model.PermissionTeamManage, Description: english.PermissionTeamManage},
		{Key: model.PermissionProjectCreate, Description: english.PermissionProjectCreate},
		{Key: model.PermissionProjectView, Description: english.PermissionProjectView},
		{Key: model.PermissionProjectManage, Description: english.PermissionProjectManage},
		{Key: model.PermissionTaskCreate, Description: english.PermissionTaskCreate},
		{Key: model.PermissionTaskUpdate, Description: english.PermissionTaskUpdate},
		{Key: model.PermissionTaskDelete, Description: english.PermissionTaskDelete},
		{Key: model.PermissionCommentCreate, Description: english.PermissionCommentCreate},
	}).Error
}
