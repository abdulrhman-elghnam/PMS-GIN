package repository

import (
	"github.com/google/uuid"
	"gorm.io/gorm"

	"app/source/database/model"
)

type Person struct {
	ID        uuid.UUID `json:"id"`
	FullName  string    `json:"fullName"`
	AvatarURL *string   `json:"avatarUrl"`
}

const PersonJSON = `json_build_object('id', u.id, 'fullName', u.full_name, 'avatarUrl', u.avatar_url)`

type Ref struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

func Member(db *gorm.DB, workspaceID, userID uuid.UUID) (model.User, error) {
	var user model.User
	err := db.Omit("PasswordHash").Take(&user,
		"id = ? AND id IN (SELECT user_id FROM workspace_members WHERE workspace_id = ?)", userID, workspaceID).Error
	return user, err
}

const VisibleProjects = `(SELECT project_id FROM project_permissions WHERE user_id = ? AND permission = 'project.view')`

func CanView(db *gorm.DB, projectID, userID uuid.UUID) (bool, error) {
	var allowed bool
	err := db.Raw("SELECT ? IN "+VisibleProjects, projectID, userID).Scan(&allowed).Error
	return allowed, err
}
