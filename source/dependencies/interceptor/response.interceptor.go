package interceptor

import (
	"mime"
	"net/http"

	"github.com/gin-gonic/gin"

	"app/source/dependencies/exception"
)

type File struct {
	Name string
	Type string
	Data []byte
}

func Handle[T any](status int, method func(*gin.Context) (T, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		result, err := method(c)
		if err != nil {
			exception.Fail(c, err)
			return
		}
		c.JSON(status, result)
	}
}

func HandleRedirect(method func(*gin.Context) (address string, err error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		address, err := method(c)
		if err != nil {
			exception.Fail(c, err)
			return
		}
		c.Redirect(http.StatusSeeOther, address)
	}
}

func HandleFile(method func(*gin.Context) (File, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		file, err := method(c)
		if err != nil {
			exception.Fail(c, err)
			return
		}
		c.Header("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": file.Name}))
		c.Data(http.StatusOK, file.Type, file.Data)
	}
}
