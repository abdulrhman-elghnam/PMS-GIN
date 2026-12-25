package board

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"app/source/dependencies/guard"
	"app/source/dependencies/io"
	shared "app/source/dependencies/service"
)

func Register(signedIn *gin.RouterGroup, db *gorm.DB, guards guard.Guard, events *io.Hub, pdf shared.PDF) {
	controller{service{db, events, pdf}}.mount(signedIn, guards)
}
