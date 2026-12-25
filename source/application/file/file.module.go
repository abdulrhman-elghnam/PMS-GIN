package file

import (
	"github.com/gin-gonic/gin"

	"app/source/dependencies/service"
)

func Register(api *gin.RouterGroup, public service.Folder) {
	controller{public}.mount(api)
}
