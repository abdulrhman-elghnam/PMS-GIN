package board

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"app/source/database/model"
	"app/source/database/repository"
	"app/source/dependencies/interceptor"
	shared "app/source/dependencies/service"
	"app/source/language"
)

const namesShown = 8

var priorities = map[model.TaskPriority]language.Message{
	model.PriorityLow:    language.PriorityLow,
	model.PriorityMedium: language.PriorityMedium,
	model.PriorityHigh:   language.PriorityHigh,
	model.PriorityUrgent: language.PriorityUrgent,
}

func (s service) report(ctx context.Context, project model.Project, chosen language.Language) (interceptor.File, error) {
	found, err := s.read(ctx, project.ID)
	if err != nil {
		return interceptor.File{}, err
	}

	today := time.Now()
	report := shared.Report{
		Title:    project.Name,
		Subtitle: chosen.Date(today) + " · " + project.Key,
		Heads: []string{
			language.ReportKey.In(chosen), language.ReportTask.In(chosen), language.ReportPriority.In(chosen),
			language.ReportAssignees.In(chosen), language.ReportDueDate.In(chosen),
		},
		Widths:      []float64{22, 74, 20, 36, 28},
		RightToLeft: chosen == language.Arabic,
	}
	for _, column := range found.Columns {
		section := shared.ReportSection{Title: column.Name, Count: strconv.Itoa(len(column.Tasks))}
		if column.WIPLimit != nil {
			section.Count = language.ReportLimit.With(len(column.Tasks), *column.WIPLimit).In(chosen)
		}
		for _, task := range column.Tasks {
			section.Rows = append(section.Rows, []string{
				task.Key, task.Title, priorities[task.Priority].In(chosen), names(task.Assignees, chosen), dueDate(task.DueDate, chosen),
			})
		}
		report.Sections = append(report.Sections, section)
	}

	data, err := s.pdf.Create(ctx, report)
	return interceptor.File{Name: project.Key + "-" + today.Format(time.DateOnly) + ".pdf", Type: "application/pdf", Data: data}, err
}

func names(people []repository.Person, chosen language.Language) string {
	var shown []string
	for _, person := range people[:min(len(people), namesShown)] {
		shown = append(shown, person.FullName)
	}
	if more := len(people) - namesShown; more > 0 {
		shown = append(shown, fmt.Sprintf("+%d", more))
	}
	return strings.Join(shown, language.ListSeparator.In(chosen))
}

func dueDate(day *string, chosen language.Language) string {
	if day == nil {
		return ""
	}
	due, err := time.Parse(time.DateOnly, *day)
	if err != nil {
		return *day
	}
	return chosen.Date(due)
}
