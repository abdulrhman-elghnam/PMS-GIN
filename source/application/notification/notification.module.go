package notification

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Register(signedIn *gin.RouterGroup, db *gorm.DB) {
	controller{service{db}}.mount(signedIn.Group("/notifications"))
}
