package notification

import (
	"time"

	"app/source/database/model"
	"app/source/database/repository"
)

type notification struct {
	repository.Entry
	Reason model.NotificationReason `json:"reason"`
	ReadAt *time.Time               `json:"readAt"`
}

type unread struct {
	Count int64 `json:"count"`
}
