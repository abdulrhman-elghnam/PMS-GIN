package user

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"app/source/database/model"
	"app/source/dependencies/guard"
	"app/source/dependencies/interceptor"
	"app/source/dependencies/pipe"
)

type controller struct{ service service }

func (c controller) mount(me *gin.RouterGroup, guards guard.Guard) {
	me.GET("", interceptor.Handle(http.StatusOK, c.read))
	me.PATCH("", interceptor.Handle(http.StatusOK, c.edit))
	me.PUT("/avatar", guards.LimitByUser("avatar", 20, time.Hour), interceptor.Handle(http.StatusOK, c.changeAvatar))
}

func (c controller) read(ctx *gin.Context) (profile, error) {
	return c.service.read(ctx.Request.Context(), guard.Current[model.User](ctx).ID)
}

func (c controller) edit(ctx *gin.Context) (profile, error) {
	user := guard.Current[model.User](ctx)
	current := fields{pipe.Text(user.FullName), user.AvatarURL}
	edited, err := pipe.Patch(ctx, current)
	if err != nil {
		return profile{}, err
	}
	return c.service.edit(ctx.Request.Context(), user.ID, current, edited)
}

func (c controller) changeAvatar(ctx *gin.Context) (profile, error) {
	file, err := pipe.File(ctx, "file", maxAvatarBytes)
	if err != nil {
		return profile{}, err
	}
	return c.service.changeAvatar(ctx.Request.Context(), guard.Current[model.User](ctx).ID, file)
}
