package team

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

func (s service) list(ctx context.Context, workspaceID uuid.UUID) ([]summary, error) {
	var found []summary
	err := s.db.WithContext(ctx).Table("teams t").
		Select("t.id, t.name, t.created_at, (SELECT count(*) FROM team_members WHERE team_id = t.id) AS member_count").
		Where("t.workspace_id = ?", workspaceID).
		Order("lower(t.name), t.id").Find(&found).Error
	return found, err
}

func (s service) read(ctx context.Context, id uuid.UUID) (details, error) {
	return find(s.db.WithContext(ctx), id)
}

func (s service) create(ctx context.Context, actor model.User, workspaceID uuid.UUID, body fields) (details, error) {
	var created details
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		team := model.Team{WorkspaceID: workspaceID, Name: string(body.Name)}
		if err := tx.Create(&team).Error; err != nil {
			return err
		}
		if err := record(tx, actor, team, "team.created", model.Changes{"name": {To: team.Name}}); err != nil {
			return err
		}
		var err error
		created, err = find(tx, team.ID)
		return err
	})
	return created, err
}

func (s service) edit(ctx context.Context, actor model.User, team model.Team, current, edited fields) (details, error) {
	var result details
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if columns, changes := repository.Diff(current, edited); len(columns) > 0 {
			if err := tx.Model(&model.Team{}).Where("id = ?", team.ID).Updates(columns).Error; err != nil {
				return err
			}
			if err := record(tx, actor, team, "team.updated", changes); err != nil {
				return err
			}
		}
		var err error
		result, err = find(tx, team.ID)
		return err
	})
	return result, err
}

func (s service) remove(ctx context.Context, actor model.User, team model.Team) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Delete(&model.Team{}, "id = ?", team.ID).Error; err != nil {
			return err
		}
		return record(tx, actor, team, "team.deleted", model.Changes{"name": {From: team.Name}})
	})
}

func (s service) addMember(ctx context.Context, actor model.User, team model.Team, userID uuid.UUID) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		person, err := repository.Member(tx, team.WorkspaceID, userID)
		if err != nil {
			return err
		}
		if err := mayGiveRoles(tx, actor, team); err != nil {
			return err
		}
		added := tx.Clauses(clause.OnConflict{DoNothing: true}).
			Create(&model.TeamMember{TeamID: team.ID, WorkspaceID: team.WorkspaceID, UserID: userID})
		if added.Error != nil || added.RowsAffected == 0 {
			return added.Error
		}
		return record(tx, actor, team, "team.member_added", model.Changes{"member": {To: person.FullName}})
	})
}

func (s service) removeMember(ctx context.Context, actor model.User, team model.Team, userID uuid.UUID) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		person, err := repository.Member(tx, team.WorkspaceID, userID)
		if err != nil {
			return err
		}
		removed := tx.Delete(&model.TeamMember{}, "team_id = ? AND user_id = ?", team.ID, userID)
		if removed.Error != nil {
			return removed.Error
		}
		if removed.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return record(tx, actor, team, "team.member_removed", model.Changes{"member": {From: person.FullName}})
	})
}

func mayGiveRoles(tx *gorm.DB, actor model.User, team model.Team) error {
	var exceeds bool
	err := tx.Raw(`
		SELECT EXISTS (
			SELECT 1 FROM project_teams pt JOIN role_permissions rp ON rp.role_id = pt.role_id
			WHERE pt.team_id = ? AND (pt.project_id, rp.permission) NOT IN (
				SELECT project_id, permission FROM project_permissions WHERE user_id = ?))`,
		team.ID, actor.ID).Scan(&exceeds).Error
	if err == nil && exceeds {
		return exception.Forbidden(language.GiverLacksTeamPermissions)
	}
	return err
}

func find(db *gorm.DB, id uuid.UUID) (details, error) {
	var found details
	err := db.Table("teams t").
		Select(`t.id, t.workspace_id, t.name, t.created_at, COALESCE((
			SELECT json_agg(`+repository.PersonJSON+` ORDER BY lower(u.full_name), u.id)
			FROM team_members tm JOIN users u ON u.id = tm.user_id WHERE tm.team_id = t.id), '[]') AS members`).
		Where("t.id = ?", id).Take(&found).Error
	return found, err
}

func record(tx *gorm.DB, actor model.User, team model.Team, action string, changes model.Changes) error {
	return tx.Create(&model.ActivityLog{
		WorkspaceID: team.WorkspaceID, ActorID: &actor.ID,
		Action: action, EntityType: "team", EntityID: team.ID, Changes: changes,
	}).Error
}
