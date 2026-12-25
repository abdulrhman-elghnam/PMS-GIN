package board

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"app/source/database/model"
	"app/source/database/repository"
	"app/source/dependencies/exception"
	"app/source/dependencies/io"
	shared "app/source/dependencies/service"
	"app/source/language"
)

type service struct {
	db     *gorm.DB
	events *io.Hub
	pdf    shared.PDF
}

func (s service) read(ctx context.Context, projectID uuid.UUID) (board, error) {
	db := s.db.WithContext(ctx)

	var rows []model.BoardColumn
	if err := db.Order("position, id").Find(&rows, "project_id = ?", projectID).Error; err != nil {
		return board{}, err
	}
	var cards []repository.Card
	err := repository.Cards(db).Where("tasks.project_id = ?", projectID).
		Order("tasks.position, tasks.number").Find(&cards).Error
	if err != nil {
		return board{}, err
	}

	tasks := map[uuid.UUID][]repository.Card{}
	for _, card := range cards {
		tasks[card.ColumnID] = append(tasks[card.ColumnID], card)
	}
	result := board{Columns: make([]columnWithTasks, len(rows))}
	for i, row := range rows {
		result.Columns[i] = columnWithTasks{toColumn(row), append([]repository.Card{}, tasks[row.ID]...)}
	}
	return result, nil
}

func (s service) create(ctx context.Context, actor model.User, project model.Project, body newColumn) (column, error) {
	row := model.BoardColumn{ProjectID: project.ID, Name: string(body.Name), Category: body.Category, WIPLimit: body.WIPLimit}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		err := tx.Raw("SELECT COALESCE(MAX(position), 0) + 1 FROM board_columns WHERE project_id = ?", project.ID).Scan(&row.Position).Error
		if err != nil {
			return err
		}
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
		return record(tx, actor, project, row.ID, "column.created", model.Changes{"name": {To: row.Name}})
	})
	if err != nil {
		return column{}, err
	}
	s.events.Publish(ctx, io.Event{Type: "column.created", ProjectID: project.ID, ActorID: actor.ID, Data: toColumn(row)})
	return toColumn(row), nil
}

func (s service) edit(ctx context.Context, actor model.User, project model.Project, row model.BoardColumn, current, edited fields) (column, error) {
	columns, changes := repository.Diff(current, edited)
	if len(columns) == 0 {
		return toColumn(row), nil
	}
	var result model.BoardColumn
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.BoardColumn{}).Where("id = ?", row.ID).Updates(columns).Error; err != nil {
			return err
		}
		if err := record(tx, actor, project, row.ID, "column.updated", changes); err != nil {
			return err
		}
		return tx.Take(&result, "id = ?", row.ID).Error
	})
	if err != nil {
		return column{}, err
	}
	s.events.Publish(ctx, io.Event{Type: "column.updated", ProjectID: project.ID, ActorID: actor.ID, Data: toColumn(result)})
	return toColumn(result), nil
}

func (s service) remove(ctx context.Context, actor model.User, project model.Project, row model.BoardColumn, targetID uuid.UUID) error {
	if targetID == row.ID {
		return exception.BadRequest(language.ChooseAnotherColumn)
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "NO KEY UPDATE"}).Take(&model.Project{}, "id = ?", project.ID).Error; err != nil {
			return err
		}
		var target model.BoardColumn
		found := tx.Limit(1).Find(&target, "id = ? AND project_id = ?", targetID, project.ID)
		if found.Error != nil {
			return found.Error
		}
		if found.RowsAffected == 0 {
			return exception.NotFound(language.TargetColumnNotFound)
		}
		if err := moveTasks(tx, row.ID, target); err != nil {
			return err
		}
		removed := tx.Delete(&model.BoardColumn{}, "id = ?", row.ID)
		if removed.Error != nil {
			return removed.Error
		}
		if removed.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return record(tx, actor, project, row.ID, "column.deleted", model.Changes{"column": {From: row.Name, To: target.Name}})
	})
	if err == nil {
		s.events.Publish(ctx, io.Event{Type: "column.deleted", ProjectID: project.ID, ActorID: actor.ID, Data: deleted{row.ID}})
	}
	return err
}

func moveTasks(tx *gorm.DB, from uuid.UUID, to model.BoardColumn) error {
	return tx.Exec(`
		UPDATE tasks SET
			column_id = @to, position = moving.position, version = version + 1, updated_at = now(),
			completed_at = CASE WHEN @done THEN COALESCE(completed_at, now()) END
		FROM (
			SELECT id, row_number() OVER (ORDER BY position, number)
				+ (SELECT COALESCE(MAX(position), 0) FROM tasks WHERE column_id = @to) AS position
			FROM tasks WHERE column_id = @from
		) moving
		WHERE tasks.id = moving.id AND tasks.column_id = @from`,
		map[string]any{"from": from, "to": to.ID, "done": to.Category == model.CategoryDone}).Error
}

func record(tx *gorm.DB, actor model.User, project model.Project, columnID uuid.UUID, action string, changes model.Changes) error {
	return tx.Create(&model.ActivityLog{
		WorkspaceID: project.WorkspaceID, ProjectID: &project.ID, ActorID: &actor.ID,
		Action: action, EntityType: "column", EntityID: columnID, Changes: changes,
	}).Error
}
