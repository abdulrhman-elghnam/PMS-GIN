package swagger

import (
	_ "embed"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/swaggest/swgui"
	"github.com/swaggest/swgui/v5emb"
)

//go:embed openapi.yaml
var specification []byte

const useNewToken = `function (answer) {
	if (answer.obj && answer.obj.accessToken) {
		ui.preauthorizeApiKey("accessToken", answer.obj.accessToken)
	}
	return answer
}`

type controller struct{}

func (c controller) mount(router *gin.Engine) {
	page := v5emb.NewHandlerWithConfig(swgui.Config{
		Title:       "Project Management System API",
		SwaggerJSON: "/openapi.yaml",
		BasePath:    "/docs",
		SettingsUI:  map[string]string{"responseInterceptor": useNewToken},
	})
	router.GET("/docs/*file", gin.WrapH(page))
	router.GET("/openapi.yaml", c.read)
}

func (c controller) read(ctx *gin.Context) {
	ctx.Data(http.StatusOK, "application/yaml", specification)
}
