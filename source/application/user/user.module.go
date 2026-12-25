package user

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"app/source/dependencies/guard"
	shared "app/source/dependencies/service"
)

func Register(signedIn *gin.RouterGroup, db *gorm.DB, guards guard.Guard, files shared.Folder, filesAddress string) {
	controller{service{db, files, filesAddress}}.mount(signedIn.Group("/me"), guards)
}
