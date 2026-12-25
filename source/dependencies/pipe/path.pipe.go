package pipe

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"app/source/dependencies/exception"
	"app/source/language"
)

func UUID(c *gin.Context, name string) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Param(name))
	if err != nil {
		return uuid.Nil, notAnID(name)
	}
	return id, nil
}

func Number(c *gin.Context, name string) (int64, error) {
	id, err := strconv.ParseInt(c.Param(name), 10, 64)
	if err != nil {
		return 0, notAnID(name)
	}
	return id, nil
}

func notAnID(name string) error { return exception.BadRequest(language.IDInvalid.With(name)) }
