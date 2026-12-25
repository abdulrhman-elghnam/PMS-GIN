package invitation

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"app/source/dependencies/guard"
	shared "app/source/dependencies/service"
)

func Register(signedIn *gin.RouterGroup, db *gorm.DB, guards guard.Guard, security shared.Security, mail shared.Mail, clientOrigin string) {
	controller{service{db, security, mail, clientOrigin}, guards}.mount(signedIn)
}
