package pipe

import (
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	"app/source/dependencies/exception"
	"app/source/language"
)

func File(c *gin.Context, field string, maxBytes int64) ([]byte, error) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
	file, _, err := c.Request.FormFile(field)
	if errors.Is(err, http.ErrMissingFile) {
		missing := exception.BadRequest(language.FieldsInvalid)
		missing.Fields = map[string]string{field: "required"}
		return nil, missing
	}
	if err != nil {
		return nil, explain(err)
	}
	defer file.Close()
	return io.ReadAll(file)
}
