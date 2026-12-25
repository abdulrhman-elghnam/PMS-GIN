package repository

import (
	"reflect"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"app/source/database/model"
)

type Entry struct {
	ID          int64         `json:"id"`
	WorkspaceID uuid.UUID     `json:"workspaceId"`
	ProjectID   *uuid.UUID    `json:"projectId"`
	Task        *TaskName     `json:"task" gorm:"serializer:json"`
	Actor       *Person       `json:"actor" gorm:"serializer:json"`
	Action      string        `json:"action"`
	EntityType  string        `json:"entityType"`
	EntityID    uuid.UUID     `json:"entityId"`
	Changes     model.Changes `json:"changes" gorm:"serializer:json"`
	CreatedAt   time.Time     `json:"createdAt"`
}

type TaskName struct {
	ID    uuid.UUID `json:"id"`
	Key   string    `json:"key"`
	Title string    `json:"title"`
}

const EntryColumns = `a.workspace_id, a.project_id, a.action, a.entity_type, a.entity_id, a.changes,
	(SELECT ` + PersonJSON + ` FROM users u WHERE u.id = a.actor_id) AS actor,
	(SELECT json_build_object('id', t.id, 'key', p.key || '-' || t.number, 'title', t.title)
		FROM tasks t JOIN projects p ON p.id = t.project_id WHERE t.id = a.task_id) AS task`

func Diff[T any](before, after T) (map[string]any, model.Changes) {
	columns, changes := map[string]any{}, model.Changes{}
	from, to := reflect.ValueOf(before), reflect.ValueOf(after)
	for i := range from.NumField() {
		field, old, edited := from.Type().Field(i), from.Field(i).Interface(), to.Field(i).Interface()
		if reflect.DeepEqual(old, edited) {
			continue
		}
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		columns[field.Name] = edited
		changes[name] = model.Change{From: old, To: edited}
	}
	return columns, changes
}

func Notify(tx *gorm.DB, activity model.ActivityLog, reason model.NotificationReason, people []uuid.UUID) ([]uuid.UUID, error) {
	var notified []uuid.UUID
	err := tx.Raw(`
		INSERT INTO notifications (workspace_id, recipient_id, activity_id, reason)
		SELECT DISTINCT a.workspace_id, pp.user_id, a.id, ?::notification_reason
		FROM activity_logs a
		JOIN project_permissions pp ON pp.project_id = a.project_id AND pp.permission = 'project.view'
		WHERE a.id = ? AND pp.user_id IN ? AND pp.user_id IS DISTINCT FROM a.actor_id
		ON CONFLICT (activity_id, recipient_id) DO NOTHING
		RETURNING recipient_id`, reason, activity.ID, people).Scan(&notified).Error
	return notified, err
}
