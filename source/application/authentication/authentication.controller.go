package authentication

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"app/source/database/model"
	"app/source/dependencies/exception"
	"app/source/dependencies/guard"
	"app/source/dependencies/interceptor"
	"app/source/dependencies/pipe"
	"app/source/language"
)

const (
	refreshCookie = "refresh_token"
	googleCookie  = "google_visit"

	googleVisitLifetime = 10 * time.Minute
)

type controller struct {
	service   service
	guards    guard.Guard
	httpsOnly bool
}

func (c controller) mount(auth, signedIn *gin.RouterGroup) {
	codes := c.guards.LimitByAddress("code", 30, time.Hour)
	auth.POST("/register/code", codes, interceptor.Handle(http.StatusNoContent, c.sendRegistrationCode))
	auth.POST("/register", c.guards.LimitByAddress("register", 30, time.Hour), interceptor.Handle(http.StatusCreated, c.register))
	auth.POST("/login", c.guards.LimitByAddress("login", 10, time.Minute), interceptor.Handle(http.StatusOK, c.login))
	auth.POST("/password/code", codes, interceptor.Handle(http.StatusNoContent, c.sendPasswordCode))
	auth.PUT("/password", c.guards.LimitByAddress("reset", 30, time.Hour), interceptor.Handle(http.StatusOK, c.resetPassword))
	auth.GET("/google", interceptor.HandleRedirect(c.goToGoogle))
	auth.GET("/google/callback", c.guards.LimitByAddress("google", 30, time.Minute), interceptor.HandleRedirect(c.returnFromGoogle))
	auth.POST("/refresh", interceptor.Handle(http.StatusOK, c.refresh))
	auth.POST("/logout", interceptor.Handle(http.StatusNoContent, c.logout))
	signedIn.PUT("/me/password", c.guards.LimitByUser("password", 10, time.Hour), interceptor.Handle(http.StatusOK, c.changePassword))
}

func (c controller) sendRegistrationCode(ctx *gin.Context) (any, error) {
	return c.sendCode(ctx, c.service.sendRegistrationCode)
}

func (c controller) sendPasswordCode(ctx *gin.Context) (any, error) {
	return c.sendCode(ctx, c.service.sendPasswordCode)
}

func (c controller) sendCode(ctx *gin.Context, send func(context.Context, string, language.Language) error) (any, error) {
	body, err := pipe.Body[recipient](ctx)
	if err != nil {
		return nil, err
	}
	if err := c.guards.Limit(ctx, "email:"+strings.ToLower(string(body.Email)), 10, 24*time.Hour); err != nil {
		return nil, exception.TooManyRequests(language.TooManyCodes)
	}
	return nil, send(ctx.Request.Context(), string(body.Email), language.Preferred(ctx))
}

func (c controller) register(ctx *gin.Context) (session, error) {
	body, err := pipe.Body[registration](ctx)
	if err != nil {
		return session{}, err
	}
	started, err := c.service.register(ctx.Request.Context(), body)
	return c.remember(ctx, started, err)
}

func (c controller) login(ctx *gin.Context) (session, error) {
	body, err := pipe.Body[credentials](ctx)
	if err != nil {
		return session{}, err
	}
	started, err := c.service.login(ctx.Request.Context(), body)
	return c.remember(ctx, started, err)
}

func (c controller) resetPassword(ctx *gin.Context) (session, error) {
	body, err := pipe.Body[passwordReset](ctx)
	if err != nil {
		return session{}, err
	}
	started, err := c.service.resetPassword(ctx.Request.Context(), body)
	return c.remember(ctx, started, err)
}

func (c controller) goToGoogle(ctx *gin.Context) (string, error) {
	query, err := pipe.Query[googleStart](ctx)
	if err != nil {
		return "", err
	}
	address, visit := c.service.goToGoogle(ctx.Request.Context(), query.Next)
	c.setCookie(ctx, googleCookie, visit, googleVisitLifetime, http.SameSiteLaxMode)
	return address, nil
}

func (c controller) returnFromGoogle(ctx *gin.Context) (string, error) {
	answer, err := pipe.Query[googleAnswer](ctx)
	if err != nil {
		return "", err
	}
	visit, _ := ctx.Cookie(googleCookie)
	c.setCookie(ctx, googleCookie, "", 0, http.SameSiteLaxMode)
	started, address := c.service.returnFromGoogle(ctx.Request.Context(), visit, answer)
	if started.refreshToken != "" {
		c.setCookie(ctx, refreshCookie, started.refreshToken, sessionLifetime, http.SameSiteStrictMode)
	}
	return address, nil
}

func (c controller) refresh(ctx *gin.Context) (session, error) {
	token, _ := ctx.Cookie(refreshCookie)
	renewed, err := c.service.refresh(ctx.Request.Context(), token)
	return c.remember(ctx, renewed, err)
}

func (c controller) logout(ctx *gin.Context) (any, error) {
	token, _ := ctx.Cookie(refreshCookie)
	c.setCookie(ctx, refreshCookie, "", 0, http.SameSiteStrictMode)
	return nil, c.service.logout(ctx.Request.Context(), token)
}

func (c controller) changePassword(ctx *gin.Context) (session, error) {
	body, err := pipe.Body[passwordChange](ctx)
	if err != nil {
		return session{}, err
	}
	started, err := c.service.changePassword(ctx.Request.Context(), guard.Current[model.User](ctx).ID, body)
	return c.remember(ctx, started, err)
}

func (c controller) remember(ctx *gin.Context, started session, err error) (session, error) {
	if err == nil {
		c.setCookie(ctx, refreshCookie, started.refreshToken, sessionLifetime, http.SameSiteStrictMode)
	}
	return started, err
}

func (c controller) setCookie(ctx *gin.Context, name, value string, lifetime time.Duration, sentFrom http.SameSite) {
	maxAge := int(lifetime.Seconds())
	if value == "" {
		maxAge = -1
	}
	http.SetCookie(ctx.Writer, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/api/v1/auth",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   c.httpsOnly,
		SameSite: sentFrom,
	})
}
