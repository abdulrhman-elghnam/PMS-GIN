package io

import (
	"context"
	"encoding/json"
	"log/slog"
	"slices"
	"sync"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Event struct {
	Type      string    `json:"type"`
	ProjectID uuid.UUID `json:"projectId"`
	ActorID   uuid.UUID `json:"actorId"`
	Data      any       `json:"data"`
}

type Hub struct {
	db *gorm.DB

	mu          sync.Mutex
	tickets     map[string]ticket
	connections map[*connection]struct{}
}

func New(db *gorm.DB) *Hub {
	return &Hub{db: db, tickets: map[string]ticket{}, connections: map[*connection]struct{}{}}
}

func (h *Hub) Publish(ctx context.Context, event Event) {
	watching := h.find(func(c *connection) bool { return c.project == event.ProjectID })
	if len(watching) == 0 {
		return
	}

	message, err := json.Marshal(event)
	if err == nil {
		watching, err = h.keepAllowed(context.WithoutCancel(ctx), event.ProjectID, watching)
	}
	if err != nil {
		slog.ErrorContext(ctx, "publish event", "type", event.Type, "project", event.ProjectID, "error", err)
		return
	}
	send(watching, message)
}

func (h *Hub) Notify(people []uuid.UUID) {
	send(h.find(func(c *connection) bool { return slices.Contains(people, c.session.UserID) }),
		[]byte(`{"type":"notification.created"}`))
}

func (h *Hub) find(test func(*connection) bool) []*connection {
	h.mu.Lock()
	defer h.mu.Unlock()
	var found []*connection
	for c := range h.connections {
		if test(c) {
			found = append(found, c)
		}
	}
	return found
}

func (h *Hub) keepAllowed(ctx context.Context, projectID uuid.UUID, watching []*connection) ([]*connection, error) {
	var ids []uuid.UUID
	for _, c := range watching {
		ids = append(ids, c.session.ID)
	}
	var sessions []struct {
		ID      uuid.UUID
		Allowed bool
	}
	err := h.db.WithContext(ctx).Raw(`
		SELECT s.id, EXISTS (SELECT 1 FROM project_permissions
				WHERE project_id = ? AND user_id = u.id AND permission = 'project.view')
			OR NOT EXISTS (SELECT 1 FROM projects WHERE id = ?) AS allowed
		FROM refresh_tokens s JOIN users u ON u.id = s.user_id
		WHERE s.id IN ? AND s.revoked_at IS NULL AND u.deactivated_at IS NULL`,
		projectID, projectID, ids).Scan(&sessions).Error
	if err != nil {
		return nil, err
	}

	canView := map[uuid.UUID]bool{}
	for _, session := range sessions {
		canView[session.ID] = session.Allowed
	}
	return slices.DeleteFunc(watching, func(c *connection) bool {
		allowed, signedIn := canView[c.session.ID]
		if !signedIn {
			c.close()
		}
		return !allowed
	}), nil
}

func send(to []*connection, message []byte) {
	for _, c := range to {
		c.push(message)
	}
}
