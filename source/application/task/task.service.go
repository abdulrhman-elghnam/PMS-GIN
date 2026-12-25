package task

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"app/source/database/model"
	"app/source/database/repository"
	"app/source/dependencies/exception"
	"app/source/dependencies/io"
	"app/source/dependencies/pipe"
	"app/source/language"
)

type service struct {
	db     *gorm.DB
	events *io.Hub
}

func (s service) list(ctx context.Context, projectID uuid.UUID, filter filters, page pipe.Page) (pipe.List[repository.Card], error) {
	before, err := page.Before()
	if err != nil {
		return pipe.List[repository.Card]{}, err
	}
	query := repository.Cards(s.db.WithContext(ctx)).
		Where("tasks.project_id = ? AND tasks.number < ?::bigint", projectID, before)
	if filter.Search != "" {
		pattern := "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(filter.Search) + "%"
		query = query.Where("(tasks.title ILIKE ? OR tasks.description ILIKE ? OR projects.key || '-' || tasks.number = upper(?))",
			pattern, pattern, filter.Search)
	}
	if filter.ColumnID != nil {
		query = query.Where("tasks.column_id = ?", filter.ColumnID)
	}
	if filter.AssigneeID != nil {
		query = query.Where("tasks.id IN (SELECT task_id FROM task_assignees WHERE user_id = ?)", filter.AssigneeID)
	}
	if filter.Priority != "" {
		query = query.Where("tasks.priority = ?", filter.Priority)
	}

	var cards []repository.Card
	err = query.Order("tasks.number DESC").Limit(page.Limit + 1).Find(&cards).Error
	return pipe.NewList(cards, page.Limit, func(last repository.Card) string { return strconv.Itoa(last.Number) }), err
}

func (s service) listMine(ctx context.Context, userID uuid.UUID, filter myFilters, page pipe.Page) (pipe.List[assignedTask], error) {
	mine := repository.Cards(s.db.WithContext(ctx)).
		Select(repository.CardColumns+`,
			json_build_object('id', projects.id, 'name', projects.name) AS project,
			json_build_object('id', workspaces.id, 'name', workspaces.name) AS workspace`).
		Joins("JOIN workspaces ON workspaces.id = tasks.workspace_id").
		Joins("JOIN task_assignees mine ON mine.task_id = tasks.id").
		Joins("JOIN workspace_members wm ON wm.workspace_id = mine.workspace_id AND wm.user_id = mine.user_id").
		Where("wm.user_id = ?", userID).
		Where("(tasks.completed_at IS NOT NULL) = ?", filter.Completed).
		Where("projects.archived_at IS NULL").
		Where("tasks.project_id IN "+repository.VisibleProjects, userID)
	if filter.Completed {
		return listCompleted(mine, page)
	}
	return listOpen(mine, page)
}

func listCompleted(mine *gorm.DB, page pipe.Page) (pipe.List[assignedTask], error) {
	if page.Cursor != "" {
		moment, id, err := page.After()
		if err != nil {
			return pipe.List[assignedTask]{}, err
		}
		if _, err := time.Parse(time.RFC3339Nano, moment); err != nil {
			return pipe.List[assignedTask]{}, pipe.BadCursor()
		}
		mine = mine.Where("(tasks.completed_at, tasks.id) < (?::timestamptz, ?)", moment, id)
	}

	var tasks []assignedTask
	err := mine.Order("tasks.completed_at DESC, tasks.id DESC").Limit(page.Limit + 1).Find(&tasks).Error
	return pipe.NewList(tasks, page.Limit, func(last assignedTask) string {
		return pipe.Cursor(last.CompletedAt.UTC().Format(time.RFC3339Nano), last.ID)
	}), err
}

func listOpen(mine *gorm.DB, page pipe.Page) (pipe.List[assignedTask], error) {
	const never = "infinity"
	const due = "COALESCE(tasks.due_date, '" + never + "')"

	if page.Cursor != "" {
		day, id, err := page.After()
		if err != nil {
			return pipe.List[assignedTask]{}, err
		}
		if day != never && !pipe.IsDate(day) {
			return pipe.List[assignedTask]{}, pipe.BadCursor()
		}
		mine = mine.Where("("+due+", tasks.id) > (?::date, ?)", day, id)
	}

	var tasks []assignedTask
	err := mine.Order(due + ", tasks.id").Limit(page.Limit + 1).Find(&tasks).Error
	return pipe.NewList(tasks, page.Limit, func(last assignedTask) string {
		if last.DueDate == nil {
			return pipe.Cursor(never, last.ID)
		}
		return pipe.Cursor(*last.DueDate, last.ID)
	}), err
}

func (s service) read(ctx context.Context, id uuid.UUID) (details, error) {
	return find(s.db.WithContext(ctx), id)
}

func (s service) create(ctx context.Context, actor model.User, project model.Project, body newTask) (details, error) {
	var created details
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		column, err := columnFor(tx, project.ID, body.ColumnID)
		if err != nil {
			return err
		}
		task := model.Task{
			WorkspaceID: project.WorkspaceID, ProjectID: project.ID, ColumnID: column.ID,
			Title: string(body.Title), Description: body.Description, Priority: body.Priority,
			CreatedBy: &actor.ID, CompletedAt: completedAt(column, nil),
		}
		if body.DueDate != nil {
			day, err := time.Parse(time.DateOnly, *body.DueDate)
			if err != nil {
				return err
			}
			task.DueDate = &day
		}
		err = tx.Raw("UPDATE projects SET last_task_number = last_task_number + 1 WHERE id = ? RETURNING last_task_number",
			project.ID).Scan(&task.Number).Error
		if err != nil {
			return err
		}
		err = tx.Raw("SELECT COALESCE(MAX(position), 0) + 1 FROM tasks WHERE column_id = ?", column.ID).Scan(&task.Position).Error
		if err != nil {
			return err
		}
		if err := tx.Create(&task).Error; err != nil {
			return err
		}
		if _, err := record(tx, actor, task, "task.created", model.Changes{"title": {To: task.Title}}); err != nil {
			return err
		}
		created, err = find(tx, task.ID)
		return err
	})
	if err != nil {
		return details{}, err
	}
	s.publish(ctx, "task.created", actor, created.Card)
	return created, nil
}

func (s service) edit(ctx context.Context, actor model.User, task model.Task, body edit) (details, error) {
	if body.Version != task.Version {
		return details{}, outdated()
	}
	columns, changes := repository.Diff(editable(task), body.fields)
	if len(columns) == 0 {
		return s.read(ctx, task.ID)
	}

	var edited details
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := update(tx, task, columns); err != nil {
			return err
		}
		if _, err := record(tx, actor, task, "task.updated", changes); err != nil {
			return err
		}
		var err error
		edited, err = find(tx, task.ID)
		return err
	})
	if err != nil {
		return details{}, err
	}
	s.publish(ctx, "task.updated", actor, edited.Card)
	return edited, nil
}

func (s service) move(ctx context.Context, actor model.User, task model.Task, body move) (details, error) {
	if body.Version != task.Version {
		return details{}, outdated()
	}

	var moved details
	var notified []uuid.UUID
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		from, err := columnFor(tx, task.ProjectID, &task.ColumnID)
		if err != nil {
			return err
		}
		to, err := columnFor(tx, task.ProjectID, &body.ColumnID)
		if err != nil {
			return err
		}
		if err := update(tx, task, map[string]any{
			"ColumnID": to.ID, "Position": *body.Position, "CompletedAt": completedAt(to, task.CompletedAt),
		}); err != nil {
			return err
		}
		if from.ID != to.ID {
			activity, err := record(tx, actor, task, "task.moved", model.Changes{"column": {From: from.Name, To: to.Name}})
			if err != nil {
				return err
			}
			var assignees []uuid.UUID
			err = tx.Model(&model.TaskAssignee{}).Where("task_id = ?", task.ID).Pluck("user_id", &assignees).Error
			if err != nil {
				return err
			}
			notified, err = repository.Notify(tx, activity, model.ReasonStatusChanged, assignees)
			if err != nil {
				return err
			}
		}
		moved, err = find(tx, task.ID)
		return err
	})
	if err != nil {
		return details{}, err
	}
	s.publish(ctx, "task.moved", actor, moved.Card)
	s.events.Notify(notified)
	return moved, nil
}

func (s service) remove(ctx context.Context, actor model.User, task model.Task) error {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		removed := tx.Delete(&model.Task{}, "id = ?", task.ID)
		if removed.Error != nil {
			return removed.Error
		}
		if removed.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		_, err := record(tx, actor, task, "task.deleted", model.Changes{"title": {From: task.Title}})
		return err
	})
	if err == nil {
		s.events.Publish(ctx, io.Event{Type: "task.deleted", ProjectID: task.ProjectID, ActorID: actor.ID, Data: deleted{task.ID}})
	}
	return err
}

func (s service) assign(ctx context.Context, actor model.User, task model.Task, userID uuid.UUID) error {
	var card details
	var notified []uuid.UUID
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		person, err := repository.Member(tx, task.WorkspaceID, userID)
		if err != nil {
			return err
		}
		allowed, err := repository.CanView(tx, task.ProjectID, userID)
		if err != nil {
			return err
		}
		if !allowed {
			return exception.Conflict(language.AssigneeCannotView)
		}
		added := tx.Clauses(clause.OnConflict{DoNothing: true}).
			Create(&model.TaskAssignee{TaskID: task.ID, WorkspaceID: task.WorkspaceID, UserID: userID})
		if added.Error != nil || added.RowsAffected == 0 {
			return added.Error
		}
		activity, err := record(tx, actor, task, "task.assigned", model.Changes{"assignee": {To: person.FullName}})
		if err != nil {
			return err
		}
		notified, err = repository.Notify(tx, activity, model.ReasonAssigned, []uuid.UUID{userID})
		if err != nil {
			return err
		}
		card, err = find(tx, task.ID)
		return err
	})
	if err != nil || card.ID == uuid.Nil {
		return err
	}
	s.publish(ctx, "task.assigned", actor, card.Card)
	s.events.Notify(notified)
	return nil
}

func (s service) unassign(ctx context.Context, actor model.User, task model.Task, userID uuid.UUID) error {
	var card details
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		person, err := repository.Member(tx, task.WorkspaceID, userID)
		if err != nil {
			return err
		}
		removed := tx.Delete(&model.TaskAssignee{}, "task_id = ? AND user_id = ?", task.ID, userID)
		if removed.Error != nil {
			return removed.Error
		}
		if removed.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		if _, err := record(tx, actor, task, "task.unassigned", model.Changes{"assignee": {From: person.FullName}}); err != nil {
			return err
		}
		card, err = find(tx, task.ID)
		return err
	})
	if err != nil {
		return err
	}
	s.publish(ctx, "task.unassigned", actor, card.Card)
	return nil
}

func (s service) publish(ctx context.Context, action string, actor model.User, card repository.Card) {
	s.events.Publish(ctx, io.Event{Type: action, ProjectID: card.ProjectID, ActorID: actor.ID, Data: card})
}

func update(tx *gorm.DB, task model.Task, columns map[string]any) error {
	columns["Version"] = gorm.Expr("version + 1")
	updated := tx.Model(&model.Task{}).Where("id = ? AND version = ?", task.ID, task.Version).Updates(columns)
	if updated.Error == nil && updated.RowsAffected == 0 {
		return outdated()
	}
	return updated.Error
}

func outdated() error {
	return exception.Conflict(language.TaskChanged)
}

func columnFor(tx *gorm.DB, projectID uuid.UUID, id *uuid.UUID) (model.BoardColumn, error) {
	query := tx.Where("project_id = ?", projectID)
	if id != nil {
		query = query.Where("id = ?", id)
	}
	var column model.BoardColumn
	found := query.Order("position, id").Limit(1).Find(&column)
	if found.Error == nil && found.RowsAffected == 0 {
		return column, exception.NotFound(language.ColumnNotFound)
	}
	return column, found.Error
}

func completedAt(column model.BoardColumn, before *time.Time) *time.Time {
	if column.Category != model.CategoryDone {
		return nil
	}
	if before != nil {
		return before
	}
	now := time.Now()
	return &now
}

func find(db *gorm.DB, id uuid.UUID) (details, error) {
	var found details
	err := repository.Cards(db).Select(repository.CardColumns+`,
		tasks.workspace_id, tasks.description, tasks.created_at, tasks.updated_at,
		(SELECT `+repository.PersonJSON+` FROM users u WHERE u.id = tasks.created_by) AS created_by`).
		Where("tasks.id = ?", id).Take(&found).Error
	return found, err
}

func record(tx *gorm.DB, actor model.User, task model.Task, action string, changes model.Changes) (model.ActivityLog, error) {
	entry := model.ActivityLog{
		WorkspaceID: task.WorkspaceID, ProjectID: &task.ProjectID, TaskID: &task.ID, ActorID: &actor.ID,
		Action: action, EntityType: "task", EntityID: task.ID, Changes: changes,
	}
	err := tx.Create(&entry).Error
	return entry, err
}
