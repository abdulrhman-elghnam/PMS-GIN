package pipe

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"app/source/dependencies/exception"
	"app/source/language"
)

const maxBodyBytes = 1 << 20

func Body[T any](c *gin.Context) (T, error) {
	var body T
	err := read(c, &body)
	return body, err
}

func Patch[T any](c *gin.Context, current T) (T, error) {
	var edited T
	encoded, err := json.Marshal(current)
	if err == nil {
		err = json.Unmarshal(encoded, &edited)
	}
	if err == nil {
		err = read(c, &edited)
	}
	return edited, err
}

func read(c *gin.Context, body any) error {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)
	if err := c.ShouldBindJSON(body); err != nil {
		return explain(err)
	}
	return nil
}

func explain(err error) error {
	var broken validator.ValidationErrors
	var wrongType *json.UnmarshalTypeError
	var tooLarge *http.MaxBytesError

	fields := map[string]string{}
	switch {
	case errors.As(err, &broken):
		for _, field := range broken {
			fields[field.Field()] = field.Tag()
			if field.Param() != "" {
				fields[field.Field()] += "=" + field.Param()
			}
		}
	case errors.As(err, &wrongType) && wrongType.Field == "":
		return exception.BadRequest(language.BodyWrongType)
	case errors.As(err, &wrongType):
		fields[wrongType.Field[strings.LastIndex(wrongType.Field, ".")+1:]] = "type"
	case errors.As(err, &tooLarge):
		return &exception.Error{
			Status:  http.StatusRequestEntityTooLarge,
			Code:    "too_large",
			Message: language.RequestTooLarge,
		}
	case errors.Is(err, io.EOF):
		return exception.BadRequest(language.BodyEmpty)
	default:
		return exception.BadRequest(language.RequestInvalid.With(err.Error()))
	}

	failure := exception.BadRequest(language.FieldsInvalid)
	failure.Fields = fields
	return failure
}
