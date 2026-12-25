package file

import (
	"errors"
	"io/fs"
	"mime"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"

	"app/source/dependencies/exception"
	"app/source/dependencies/service"
	"app/source/language"
)

type controller struct{ public service.Folder }

func (c controller) mount(api *gin.RouterGroup) {
	api.GET("/files/:name", c.read)
}

func (c controller) read(ctx *gin.Context) {
	name := ctx.Param("name")
	data, err := c.public.Read(name)
	if errors.Is(err, fs.ErrNotExist) {
		err = exception.NotFound(language.NotFound)
	}
	if err != nil {
		exception.Fail(ctx, err)
		return
	}
	ctx.Header("Cache-Control", "public, max-age=31536000, immutable")
	ctx.Header("X-Content-Type-Options", "nosniff")
	ctx.Data(http.StatusOK, mime.TypeByExtension(filepath.Ext(name)), data)
}
