package pipe

import (
	"math"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"app/source/dependencies/exception"
	"app/source/language"
)

func Query[T any](c *gin.Context) (T, error) {
	var query T
	if err := c.ShouldBindQuery(&query); err != nil {
		return query, explain(err)
	}
	return query, nil
}

type Page struct {
	Cursor string `form:"cursor"`
	Limit  int    `form:"limit,default=50" binding:"min=1,max=100"`
}

func (p Page) Before() (int64, error) {
	if p.Cursor == "" {
		return math.MaxInt64, nil
	}
	number, err := strconv.ParseInt(p.Cursor, 10, 64)
	if err != nil {
		return 0, BadCursor()
	}
	return number, nil
}

func (p Page) After() (value string, id uuid.UUID, err error) {
	value, last, _ := strings.Cut(p.Cursor, "_")
	id, err = uuid.Parse(last)
	if err != nil {
		return "", uuid.Nil, BadCursor()
	}
	return value, id, nil
}

func Cursor(value string, id uuid.UUID) string { return value + "_" + id.String() }

func BadCursor() error {
	return exception.BadRequest(language.CursorInvalid)
}

type List[T any] struct {
	Items      []T     `json:"items"`
	NextCursor *string `json:"nextCursor"`
}

func NewList[T any](rows []T, limit int, cursor func(last T) string) List[T] {
	if len(rows) <= limit {
		return List[T]{Items: rows}
	}
	next := cursor(rows[limit-1])
	return List[T]{Items: rows[:limit], NextCursor: &next}
}
