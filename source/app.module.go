package main

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"app/source/application/activity"
	"app/source/application/authentication"
	"app/source/application/board"
	"app/source/application/comment"
	"app/source/application/file"
	"app/source/application/invitation"
	"app/source/application/member"
	"app/source/application/notification"
	"app/source/application/project"
	"app/source/application/realtime"
	"app/source/application/role"
	"app/source/application/swagger"
	"app/source/application/task"
	"app/source/application/team"
	"app/source/application/user"
	"app/source/application/workspace"
	"app/source/configuration"
	"app/source/dependencies/exception"
	"app/source/dependencies/guard"
	"app/source/dependencies/io"
	"app/source/dependencies/middleware"
	"app/source/dependencies/service"
	"app/source/language"
)

func NewRouter(db *gorm.DB, rdb *redis.Client, env configuration.Environment) (*gin.Engine, error) {
	router := gin.New()
	if err := router.SetTrustedProxies(env.TrustedProxies); err != nil {
		return nil, fmt.Errorf("TRUSTED_PROXIES must hold addresses such as 172.16.0.0/12: %w", err)
	}
	router.Use(middleware.RequestID, middleware.Logger, middleware.Recovery(), middleware.CORS(env.ClientOrigin))
	router.NoRoute(func(c *gin.Context) {
		exception.Fail(c, exception.NotFound(language.AddressUnknown))
	})

	app := appController{appService{db}}
	router.GET("/health", app.health)
	if gin.IsDebugging() {
		swagger.Register(router)
	}

	security, err := service.NewSecurity(env.EncryptionKey)
	if err != nil {
		return nil, err
	}
	mail, err := service.NewResendMail(env.ResendAPIKey, env.MailFrom)
	if env.MailHost != "" {
		mail, err = service.NewMailboxMail(env.MailHost, env.MailPort, env.AppMail, env.AppPassword)
	}
	if err != nil {
		return nil, err
	}
	storage, err := service.NewStorage("source/storage")
	if err != nil {
		return nil, err
	}
	tokens := service.NewTokens(env.AccessTokenSecret)
	codes := service.NewCodes(rdb, security)
	pdf := service.NewPDF(service.NewCache(rdb))
	guards := guard.New(db, rdb, tokens)
	events := io.New(db)

	api := router.Group("/api/v1")
	public := api.Group("", guards.LimitByAddress("public", 600, time.Minute))
	signedIn := api.Group("", guards.SignedIn, guards.LimitByUser("user", 300, time.Minute))

	address := env.ServerOrigin + api.BasePath()
	google := service.NewGoogle(env.GoogleClientID, env.GoogleClientSecret, address+"/auth/google/callback")
	if err := authentication.Register(public, signedIn, db, guards, security, tokens, codes, mail, google, env.ClientOrigin); err != nil {
		return nil, err
	}
	realtime.Register(public, signedIn, guards, events, env.ClientOrigin)
	file.Register(api, storage.Public)
	user.Register(signedIn, db, guards, storage.Public, address+"/files/")
	workspace.Register(signedIn, db, guards)
	member.Register(signedIn, db, guards)
	invitation.Register(signedIn, db, guards, security, mail, env.ClientOrigin)
	role.Register(signedIn, db, guards)
	team.Register(signedIn, db, guards)
	project.Register(signedIn, db, guards, events)
	board.Register(signedIn, db, guards, events, pdf)
	task.Register(signedIn, db, guards, events)
	comment.Register(signedIn, db, guards, events)
	activity.Register(signedIn, db, guards)
	notification.Register(signedIn, db)

	return router, nil
}
