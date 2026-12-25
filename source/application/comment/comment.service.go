package comment

import (
	"context"
	"strconv"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"app/source/database/model"
	"app/source/database/repository"
	"app/source/dependencies/io"
	"app/source/dependencies/pipe"
)

type service struct {
	db     *gorm.DB
	events *io.Hub
}

func (s service) list(ctx context.Context, taskID uuid.UUID, page pipe.Page) (pipe.List[comment], error) {
	query := comments(s.db.WithContext(ctx)).Where("c.task_id = ?", taskID)
	if page.Cursor != "" {
		value, id, err := page.After()
		if err != nil {
			return pipe.List[comment]{}, err
		}
		micros, err := strconv.ParseInt(value, 10, 64)
		if err != nil || micros < 0 {
			return pipe.List[comment]{}, pipe.BadCursor()
		}
		query = query.Where("(c.created_at, c.id) > (?, ?)", time.UnixMicro(micros), id)
	}

	var found []comment
	err := query.Order("c.created_at, c.id").Limit(page.Limit + 1).Find(&found).Error
	return pipe.NewList(found, page.Limit, func(last comment) string {
		return pipe.Cursor(strconv.FormatInt(last.CreatedAt.UnixMicro(), 10), last.ID)
	}), err
}

func (s service) create(ctx context.Context, actor model.User, task model.Task, body newComment) (comment, error) {
	var created comment
	var notified []uuid.UUID
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		row := model.TaskComment{TaskID: task.ID, AuthorID: &actor.ID, Body: string(body.Body)}
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
		activity, err := record(tx, actor, task, row.ID, "comment.created")
		if err != nil {
			return err
		}

		var involved []uuid.UUID
		err = tx.Raw(`
			SELECT user_id FROM task_assignees WHERE task_id = ?
			UNION SELECT created_by FROM tasks WHERE id = ? AND created_by IS NOT NULL`, task.ID, task.ID).Scan(&involved).Error
		if err != nil {
			return err
		}
		mentioned, err := repository.Notify(tx, activity, model.ReasonMentioned, body.Mentions)
		if err != nil {
			return err
		}
		commented, err := repository.Notify(tx, activity, model.ReasonCommented, involved)
		if err != nil {
			return err
		}
		notified = append(mentioned, commented...)

		created, err = find(tx, row.ID)
		return err
	})
	if err != nil {
		return comment{}, err
	}
	s.events.Publish(ctx, io.Event{Type: "comment.created", ProjectID: task.ProjectID, ActorID: actor.ID, Data: created})
	s.events.Notify(notified)
	return created, nil
}

func (s service) edit(ctx context.Context, actor model.User, task model.Task, row model.TaskComment, body fields) (comment, error) {
	if string(body.Body) == row.Body {
		return find(s.db.WithContext(ctx), row.ID)
	}
	var edited comment
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		err := tx.Model(&model.TaskComment{}).Where("id = ?", row.ID).
			Updates(map[string]any{"body": body.Body, "edited_at": time.Now()}).Error
		if err != nil {
			return err
		}
		if _, err := record(tx, actor, task, row.ID, "comment.updated"); err != nil {
			return err
		}
		edited, err = find(tx, row.ID)
		return err
	})
	if err != nil {
		return comment{}, err
	}
	s.events.Publish(ctx, io.Event{Type: "comment.updated", ProjectID: task.ProjectID, ActorID: actor.ID, Data: edited})
	return edited, nil
}

func (s service) remove(ctx context.Context, actor model.User, task model.Task, row model.TaskComment) error {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		removed := tx.Delete(&model.TaskComment{}, "id = ?", row.ID)
		if removed.Error != nil {
			return removed.Error
		}
		if removed.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		_, err := record(tx, actor, task, row.ID, "comment.deleted")
		return err
	})
	if err == nil {
		s.events.Publish(ctx, io.Event{Type: "comment.deleted", ProjectID: task.ProjectID, ActorID: actor.ID, Data: deleted{row.ID, task.ID}})
	}
	return err
}

func find(db *gorm.DB, id uuid.UUID) (comment, error) {
	var found comment
	err := comments(db).Where("c.id = ?", id).Take(&found).Error
	return found, err
}

func comments(db *gorm.DB) *gorm.DB {
	return db.Table("task_comments c").
		Select(`c.id, c.task_id, c.body, c.created_at, c.edited_at,
			(SELECT ` + repository.PersonJSON + ` FROM users u WHERE u.id = c.author_id) AS author`)
}

func record(tx *gorm.DB, actor model.User, task model.Task, commentID uuid.UUID, action string) (model.ActivityLog, error) {
	entry := model.ActivityLog{
		WorkspaceID: task.WorkspaceID, ProjectID: &task.ProjectID, TaskID: &task.ID, ActorID: &actor.ID,
		Action: action, EntityType: "comment", EntityID: commentID,
	}
	err := tx.Create(&entry).Error
	return entry, err
}
