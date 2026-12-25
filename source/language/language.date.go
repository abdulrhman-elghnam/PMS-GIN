package language

import (
	"fmt"
	"time"

	"app/source/language/arabic"
	"app/source/language/english"
)

func (l Language) Date(day time.Time) string {
	months := english.Months
	if l == Arabic {
		months = arabic.Months
	}
	return fmt.Sprintf("%d %s %d", day.Day(), months[day.Month()-1], day.Year())
}
