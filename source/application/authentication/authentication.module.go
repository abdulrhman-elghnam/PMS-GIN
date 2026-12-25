package authentication

import (
	"crypto/rand"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"app/source/database/model"
	"app/source/dependencies/guard"
	shared "app/source/dependencies/service"
)

func Register(public, signedIn *gin.RouterGroup, db *gorm.DB, guards guard.Guard, security shared.Security, tokens shared.Tokens, codes shared.Codes, mail shared.Mail, clientOrigin string) error {
	hash, err := security.HashPassword(rand.Text())
	if err != nil {
		return err
	}
	controller{
		service:   service{db, security, tokens, codes, mail, clientOrigin, gin.IsDebugging(), model.User{PasswordHash: hash}},
		guards:    guards,
		httpsOnly: strings.HasPrefix(clientOrigin, "https://"),
	}.mount(public.Group("/auth"), signedIn)
	return nil
}
