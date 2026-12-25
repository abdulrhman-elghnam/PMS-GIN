package project

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"app/source/dependencies/guard"
	"app/source/dependencies/io"
)

func Register(signedIn *gin.RouterGroup, db *gorm.DB, guards guard.Guard, events *io.Hub) {
	controller{service{db, events}, guards}.mount(signedIn)
}
