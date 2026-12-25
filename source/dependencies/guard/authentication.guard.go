package guard

import (
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis_rate/v10"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"app/source/database/model"
	"app/source/dependencies/exception"
	"app/source/dependencies/service"
	"app/source/language"
)

type Guard struct {
	db      *gorm.DB
	limiter *redis_rate.Limiter
	tokens  service.Tokens
}

func New(db *gorm.DB, rdb *redis.Client, tokens service.Tokens) Guard {
	return Guard{db, redis_rate.NewLimiter(rdb), tokens}
}

func (g Guard) SignedIn(c *gin.Context) {
	user, session, err := g.caller(c)
	if err != nil {
		exception.Fail(c, err)
		return
	}
	keep(c, user)
	keep(c, session)
}

func Current[T any](c *gin.Context) T {
	value, loaded := c.Get(key[T]{})
	if !loaded {
		panic(fmt.Sprintf("no guard on this route loads a %T", *new(T)))
	}
	return value.(T)
}

type key[T any] struct{}

func keep[T any](c *gin.Context, value T) { c.Set(key[T]{}, value) }

func (g Guard) caller(c *gin.Context) (model.User, service.Session, error) {
	nobody := exception.Unauthenticated(language.SignInRequired)

	scheme, token, _ := strings.Cut(c.GetHeader("Authorization"), " ")
	session, err := g.tokens.Validate(token)
	if err != nil || !strings.EqualFold(scheme, "Bearer") {
		return model.User{}, service.Session{}, nobody
	}

	var user model.User
	found := g.db.WithContext(c.Request.Context()).Omit("PasswordHash").Limit(1).Find(&user, `
		id = ? AND deactivated_at IS NULL AND EXISTS (
			SELECT 1 FROM refresh_tokens WHERE id = ? AND user_id = users.id AND revoked_at IS NULL)`,
		session.UserID, session.ID)
	if found.Error != nil {
		return model.User{}, service.Session{}, found.Error
	}
	if found.RowsAffected == 0 {
		return model.User{}, service.Session{}, nobody
	}
	return user, session, nil
}
