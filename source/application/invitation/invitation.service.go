package invitation

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"app/source/database/model"
	"app/source/database/repository"
	"app/source/dependencies/exception"
	shared "app/source/dependencies/service"
	"app/source/language"
)

const lifetime = 7 * 24 * time.Hour

type service struct {
	db           *gorm.DB
	security     shared.Security
	mail         shared.Mail
	clientOrigin string
}

func (s service) list(ctx context.Context, workspaceID uuid.UUID) ([]invitation, error) {
	var found []invitation
	err := pending(s.db.WithContext(ctx), workspaceID).Order("i.created_at DESC, i.id").Find(&found).Error
	return found, err
}

func (s service) create(ctx context.Context, actor model.User, workspace model.Workspace, email string, role model.Role, chosen language.Language) (sent, error) {
	token, hash := s.security.NewToken()
	created := sent{Token: token}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var members int64
		err := tx.Table("workspace_members").Joins("JOIN users ON users.id = user_id").
			Where("workspace_id = ? AND email = ?", workspace.ID, email).Count(&members).Error
		if err != nil {
			return err
		}
		if members > 0 {
			return exception.Conflict(language.PersonAlreadyMember)
		}

		err = tx.Delete(&model.WorkspaceInvitation{},
			"workspace_id = ? AND email = ? AND accepted_at IS NULL AND expires_at <= now()", workspace.ID, email).Error
		if err != nil {
			return err
		}

		row := model.WorkspaceInvitation{
			WorkspaceID: workspace.ID, Email: email, RoleID: role.ID,
			TokenHash: hash, InvitedBy: &actor.ID, ExpiresAt: time.Now().Add(lifetime),
		}
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
		if err := record(tx, actor, workspace.ID, "member.invited", "invitation", row.ID, model.Changes{
			"email": {To: email},
			"role":  {To: role.Name},
		}); err != nil {
			return err
		}
		return pending(tx, workspace.ID).Where("i.id = ?", row.ID).Take(&created.invitation).Error
	})
	if err != nil {
		return sent{}, err
	}

	err = s.mail.Send(ctx, shared.Letter{
		To:          email,
		Subject:     language.InvitationSubject.With(actor.FullName, workspace.Name).In(chosen),
		Text:        language.InvitationText.With(actor.FullName, workspace.Name, role.Name, email).In(chosen),
		Button:      language.InvitationButton.In(chosen),
		Link:        s.clientOrigin + "/invitation#" + token,
		Note:        language.InvitationNote.With(chosen.Date(created.ExpiresAt)).In(chosen),
		RightToLeft: chosen == language.Arabic,
	})
	if err != nil {
		slog.WarnContext(ctx, "invitation not emailed", "invitation", created.ID, "error", err)
	}
	created.Emailed = err == nil
	return created, nil
}

func (s service) cancel(ctx context.Context, actor model.User, workspaceID, id uuid.UUID) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var cancelled []model.WorkspaceInvitation
		err := tx.Clauses(clause.Returning{}).
			Delete(&cancelled, "id = ? AND workspace_id = ? AND accepted_at IS NULL", id, workspaceID).Error
		if err != nil {
			return err
		}
		if len(cancelled) == 0 {
			return gorm.ErrRecordNotFound
		}
		return record(tx, actor, workspaceID, "invitation.cancelled", "invitation", id, model.Changes{"email": {From: cancelled[0].Email}})
	})
}

func (s service) accept(ctx context.Context, user model.User, token string) (accepted, error) {
	var joined accepted
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var invitation model.WorkspaceInvitation
		found := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Limit(1).Find(&invitation, "token_hash = ?", s.security.HashToken(token))
		if found.Error != nil {
			return found.Error
		}
		if found.RowsAffected == 0 {
			return exception.NotFound(language.InvitationNotFound)
		}
		if !strings.EqualFold(invitation.Email, user.Email) {
			return exception.Forbidden(language.InvitationForAnotherEmail)
		}
		now := time.Now()
		if !invitation.IsOpen(now) {
			return exception.Conflict(language.InvitationExpired)
		}

		member := model.WorkspaceMember{WorkspaceID: invitation.WorkspaceID, UserID: user.ID, RoleID: invitation.RoleID}
		if err := tx.Create(&member).Error; err != nil {
			return err
		}
		if err := tx.Model(&invitation).Update("accepted_at", now).Error; err != nil {
			return err
		}
		joined.WorkspaceID = invitation.WorkspaceID
		return record(tx, user, invitation.WorkspaceID, "member.joined", "member", user.ID, model.Changes{"member": {To: user.FullName}})
	})
	return joined, err
}

func pending(db *gorm.DB, workspaceID uuid.UUID) *gorm.DB {
	return db.Table("workspace_invitations i").
		Select(`i.id, i.email, i.expires_at, i.created_at, json_build_object('id', r.id, 'name', r.name) AS role,
			(SELECT `+repository.PersonJSON+` FROM users u WHERE u.id = i.invited_by) AS invited_by`).
		Joins("JOIN roles r ON r.id = i.role_id").
		Where("i.workspace_id = ? AND i.accepted_at IS NULL", workspaceID)
}

func record(tx *gorm.DB, actor model.User, workspaceID uuid.UUID, action, entityType string, entityID uuid.UUID, changes model.Changes) error {
	return tx.Create(&model.ActivityLog{
		WorkspaceID: workspaceID, ActorID: &actor.ID,
		Action: action, EntityType: entityType, EntityID: entityID, Changes: changes,
	}).Error
}
