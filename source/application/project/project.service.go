package project

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"app/source/database/model"
	"app/source/database/repository"
	"app/source/dependencies/io"
)

type service struct {
	db     *gorm.DB
	events *io.Hub
}

func (s service) list(ctx context.Context, workspaceID, userID uuid.UUID) ([]summary, error) {
	var found []summary
	err := s.db.WithContext(ctx).Model(&model.Project{}).
		Where("workspace_id = ?", workspaceID).
		Where("id IN "+repository.VisibleProjects, userID).
		Order("archived_at IS NOT NULL, lower(name), id").Find(&found).Error
	return found, err
}

func (s service) create(ctx context.Context, actor model.User, workspaceID uuid.UUID, body newProject) (summary, error) {
	project := model.Project{
		WorkspaceID: workspaceID, Key: body.Key, Name: string(body.Name),
		Description: body.Description, CreatedBy: &actor.ID,
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&project).Error; err != nil {
			return err
		}
		if err := tx.Create(&[]model.BoardColumn{
			{ProjectID: project.ID, Name: "Todo", Category: model.CategoryTodo, Position: 1},
			{ProjectID: project.ID, Name: "In Progress", Category: model.CategoryInProgress, Position: 2},
			{ProjectID: project.ID, Name: "Done", Category: model.CategoryDone, Position: 3},
		}).Error; err != nil {
			return err
		}
		var lead model.Role
		err := tx.Take(&lead, "workspace_id = ? AND name = ? AND is_default", workspaceID, model.RoleProjectLead).Error
		if err != nil {
			return err
		}
		if err := tx.Create(&model.ProjectMember{
			ProjectID: project.ID, WorkspaceID: workspaceID, UserID: actor.ID, RoleID: lead.ID,
		}).Error; err != nil {
			return err
		}
		return record(tx, actor, project, "project.created", model.Changes{"name": {To: project.Name}})
	})
	return toSummary(project), err
}

func (s service) edit(ctx context.Context, actor model.User, project model.Project, current, edited fields) (summary, error) {
	columns, changes := repository.Diff(current, edited)
	if len(columns) == 0 {
		return toSummary(project), nil
	}
	if _, toggled := columns["Archived"]; toggled {
		delete(columns, "Archived")
		columns["ArchivedAt"] = nil
		if edited.Archived {
			columns["ArchivedAt"] = time.Now()
		}
	}

	var result model.Project
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.Project{}).Where("id = ?", project.ID).Updates(columns).Error; err != nil {
			return err
		}
		if err := record(tx, actor, project, "project.updated", changes); err != nil {
			return err
		}
		return tx.Take(&result, "id = ?", project.ID).Error
	})
	if err != nil {
		return summary{}, err
	}
	s.events.Publish(ctx, io.Event{Type: "project.updated", ProjectID: project.ID, ActorID: actor.ID, Data: toSummary(result)})
	return toSummary(result), nil
}

func (s service) remove(ctx context.Context, actor model.User, project model.Project) error {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := repository.DeleteProjects(tx, "id = ?", project.ID); err != nil {
			return err
		}
		return record(tx, actor, project, "project.deleted", model.Changes{"name": {From: project.Name}})
	})
	if err == nil {
		s.events.Publish(ctx, io.Event{Type: "project.deleted", ProjectID: project.ID, ActorID: actor.ID, Data: deleted{project.ID}})
	}
	return err
}

func (s service) access(ctx context.Context, project model.Project) (access, error) {
	db := s.db.WithContext(ctx)
	found := access{People: []person{}, Teams: []team{}}

	err := db.Raw(`
		SELECT u.id, u.full_name, u.avatar_url, json_agg(
			json_build_object('id', r.id, 'name', r.name, 'source', given.source, 'teamId', given.team_id)
			ORDER BY given.source, r.name, given.team_id) AS roles
		FROM (
			SELECT wm.user_id, wm.role_id, 'workspace' AS source, NULL::uuid AS team_id
			FROM workspace_members wm
			JOIN role_permissions rp ON rp.role_id = wm.role_id AND rp.permission = 'project.view'
			WHERE wm.workspace_id = ?
			UNION ALL
			SELECT user_id, role_id, 'project', NULL FROM project_members WHERE project_id = ?
			UNION ALL
			SELECT tm.user_id, pt.role_id, 'team', pt.team_id
			FROM project_teams pt JOIN team_members tm ON tm.team_id = pt.team_id
			WHERE pt.project_id = ?
		) given
		JOIN users u ON u.id = given.user_id
		JOIN roles r ON r.id = given.role_id
		GROUP BY u.id
		ORDER BY lower(u.full_name), u.id`, project.WorkspaceID, project.ID, project.ID).Scan(&found.People).Error
	if err != nil {
		return found, err
	}
	err = db.Raw(`
		SELECT t.id, t.name, json_build_object('id', r.id, 'name', r.name) AS role
		FROM project_teams pt JOIN teams t ON t.id = pt.team_id JOIN roles r ON r.id = pt.role_id
		WHERE pt.project_id = ?
		ORDER BY lower(t.name), t.id`, project.ID).Scan(&found.Teams).Error
	return found, err
}

func (s service) setMember(ctx context.Context, actor model.User, project model.Project, userID uuid.UUID, role model.Role) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		person, err := repository.Member(tx, project.WorkspaceID, userID)
		if err != nil {
			return err
		}
		before, err := roleName(tx.Model(&model.ProjectMember{}).Where("project_id = ? AND user_id = ?", project.ID, userID))
		if err != nil || before == role.Name {
			return err
		}
		if err := replaceRole(tx, "user_id").Create(&model.ProjectMember{
			ProjectID: project.ID, WorkspaceID: project.WorkspaceID, UserID: userID, RoleID: role.ID,
		}).Error; err != nil {
			return err
		}
		return record(tx, actor, project, "project.member_set", roleChanges("member", person.FullName, before, role))
	})
}

func (s service) removeMember(ctx context.Context, actor model.User, project model.Project, userID uuid.UUID) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		person, err := repository.Member(tx, project.WorkspaceID, userID)
		if err != nil {
			return err
		}
		removed := tx.Delete(&model.ProjectMember{}, "project_id = ? AND user_id = ?", project.ID, userID)
		if removed.Error != nil {
			return removed.Error
		}
		if removed.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return record(tx, actor, project, "project.member_removed", model.Changes{"member": {From: person.FullName}})
	})
}

func (s service) setTeam(ctx context.Context, actor model.User, project model.Project, teamID uuid.UUID, role model.Role) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var team model.Team
		if err := tx.Take(&team, "id = ? AND workspace_id = ?", teamID, project.WorkspaceID).Error; err != nil {
			return err
		}
		before, err := roleName(tx.Model(&model.ProjectTeam{}).Where("project_id = ? AND team_id = ?", project.ID, teamID))
		if err != nil || before == role.Name {
			return err
		}
		if err := replaceRole(tx, "team_id").Create(&model.ProjectTeam{
			ProjectID: project.ID, WorkspaceID: project.WorkspaceID, TeamID: teamID, RoleID: role.ID,
		}).Error; err != nil {
			return err
		}
		return record(tx, actor, project, "project.team_set", roleChanges("team", team.Name, before, role))
	})
}

func (s service) removeTeam(ctx context.Context, actor model.User, project model.Project, teamID uuid.UUID) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var team model.Team
		if err := tx.Take(&team, "id = ? AND workspace_id = ?", teamID, project.WorkspaceID).Error; err != nil {
			return err
		}
		removed := tx.Delete(&model.ProjectTeam{}, "project_id = ? AND team_id = ?", project.ID, teamID)
		if removed.Error != nil {
			return removed.Error
		}
		if removed.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return record(tx, actor, project, "project.team_removed", model.Changes{"team": {From: team.Name}})
	})
}

func roleName(holder *gorm.DB) (any, error) {
	var names []string
	err := holder.Joins("JOIN roles ON roles.id = role_id").Pluck("roles.name", &names).Error
	if err != nil || len(names) == 0 {
		return nil, err
	}
	return names[0], nil
}

func replaceRole(tx *gorm.DB, holder string) *gorm.DB {
	return tx.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "project_id"}, {Name: holder}},
		DoUpdates: clause.AssignmentColumns([]string{"role_id"}),
	})
}

func roleChanges(kind, name string, before any, role model.Role) model.Changes {
	holder := model.Change{To: name}
	if before != nil {
		holder.From = name
	}
	return model.Changes{kind: holder, "role": {From: before, To: role.Name}}
}

func record(tx *gorm.DB, actor model.User, project model.Project, action string, changes model.Changes) error {
	return tx.Create(&model.ActivityLog{
		WorkspaceID: project.WorkspaceID, ProjectID: &project.ID, ActorID: &actor.ID,
		Action: action, EntityType: "project", EntityID: project.ID, Changes: changes,
	}).Error
}
