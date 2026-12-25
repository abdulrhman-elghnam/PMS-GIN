package realtime

import (
	"github.com/gin-gonic/gin"

	"app/source/dependencies/guard"
	"app/source/dependencies/io"
)

func Register(public, signedIn *gin.RouterGroup, guards guard.Guard, events *io.Hub, clientOrigin string) {
	controller{events, clientOrigin}.mount(public, signedIn, guards)
}
