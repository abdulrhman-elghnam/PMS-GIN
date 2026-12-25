package model

import (
	"time"

	"github.com/google/uuid"
)

type NotificationReason string

const (
	ReasonAssigned      NotificationReason = "assigned"
	ReasonMentioned     NotificationReason = "mentioned"
	ReasonCommented     NotificationReason = "commented"
	ReasonStatusChanged NotificationReason = "status_changed"
	ReasonDueSoon       NotificationReason = "due_soon"
)

type Notification struct {
	ID          int64              `gorm:"primaryKey;generated:identity always;index:notifications_feed_idx,priority:2,sort:desc"`
	WorkspaceID uuid.UUID          `gorm:"type:uuid;not null;index:notifications_member_idx,priority:1"`
	RecipientID uuid.UUID          `gorm:"type:uuid;not null;uniqueIndex:notifications_activity_id_recipient_id_key,priority:2;index:notifications_feed_idx,priority:1;index:notifications_unread_idx,where:read_at IS NULL;index:notifications_member_idx,priority:2"`
	ActivityID  int64              `gorm:"not null;uniqueIndex:notifications_activity_id_recipient_id_key,priority:1"`
	Reason      NotificationReason `gorm:"type:notification_reason;not null"`
	ReadAt      *time.Time
	CreatedAt   time.Time `gorm:"not null;default:now()"`

	Activity *ActivityLog     `gorm:"->;constraint:OnDelete:CASCADE"`
	Member   *WorkspaceMember `gorm:"->;belongsTo;foreignKey:WorkspaceID,RecipientID;references:WorkspaceID,UserID;constraint:OnDelete:CASCADE"`
}
