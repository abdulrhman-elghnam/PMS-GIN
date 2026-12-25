package exception

import (
	"cmp"
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"

	"app/source/language"
)

type answer struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

func Fail(c *gin.Context, err error) {
	if errors.Is(c.Request.Context().Err(), context.Canceled) {
		c.AbortWithStatus(499)
		return
	}

	failure := toError(err)
	switch failure.Status {
	case http.StatusUnauthorized:
		c.Header("WWW-Authenticate", "Bearer")
	case http.StatusInternalServerError:
		_ = c.Error(err)
	}
	c.AbortWithStatusJSON(failure.Status, answer{
		Code:    failure.Code,
		Message: failure.Message.In(language.Preferred(c)),
		Fields:  failure.Fields,
	})
}

func toError(err error) *Error {
	var known *Error
	if errors.As(err, &known) {
		return known
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return NotFound(language.NotFound)
	}

	var database *pgconn.PgError
	if errors.As(err, &database) {
		switch database.Code {
		case "23505":
			return Conflict(cmp.Or(conflicts[database.ConstraintName], language.AlreadyExists))
		case "23503":
			return Conflict(cmp.Or(conflicts[database.ConstraintName], language.MissingOrInUse))
		case "40P01":
			return Conflict(language.ChangedMeanwhile)
		case "22021":
			return BadRequest(language.UnsavableCharacter)
		}
	}
	return &Error{
		Status:  http.StatusInternalServerError,
		Code:    "internal",
		Message: language.ServerError,
	}
}

var conflicts = map[string]language.Message{
	"users_email_key":                   language.EmailTaken,
	"workspaces_slug_key":               language.SlugTaken,
	"workspace_members_pkey":            language.AlreadyMember,
	"workspace_invitations_open_idx":    language.AlreadyInvited,
	"roles_workspace_id_name_key":       language.RoleNameTaken,
	"teams_workspace_id_name_key":       language.TeamNameTaken,
	"projects_workspace_id_key_key":     language.ProjectKeyTaken,
	"board_columns_project_id_name_key": language.ColumnNameTaken,

	"workspace_members_role_id_workspace_id_fkey":     language.RoleInUse,
	"workspace_invitations_role_id_workspace_id_fkey": language.RoleInUse,
	"project_members_role_id_workspace_id_fkey":       language.RoleInUse,
	"project_teams_role_id_workspace_id_fkey":         language.RoleInUse,

	"tasks_column_id_project_id_fkey": language.ColumnChanged,
}
