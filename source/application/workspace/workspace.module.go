package workspace

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"app/source/dependencies/guard"
)

func Register(signedIn *gin.RouterGroup, db *gorm.DB, guards guard.Guard) {
	controller{service{db}}.mount(signedIn.Group("/workspaces"), guards)
}
