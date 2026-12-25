package notification

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"app/source/database/model"
	"app/source/dependencies/guard"
	"app/source/dependencies/interceptor"
	"app/source/dependencies/pipe"
)

type controller struct{ service service }

func (c controller) mount(notifications *gin.RouterGroup) {
	notifications.GET("", interceptor.Handle(http.StatusOK, c.list))
	notifications.GET("/unread-count", interceptor.Handle(http.StatusOK, c.countUnread))
	notifications.POST("/:notificationId/read", interceptor.Handle(http.StatusNoContent, c.read))
	notifications.POST("/read-all", interceptor.Handle(http.StatusNoContent, c.readAll))
}

func (c controller) list(ctx *gin.Context) (pipe.List[notification], error) {
	page, err := pipe.Query[pipe.Page](ctx)
	if err != nil {
		return pipe.List[notification]{}, err
	}
	return c.service.list(ctx.Request.Context(), guard.Current[model.User](ctx).ID, page)
}

func (c controller) countUnread(ctx *gin.Context) (unread, error) {
	return c.service.countUnread(ctx.Request.Context(), guard.Current[model.User](ctx).ID)
}

func (c controller) read(ctx *gin.Context) (any, error) {
	id, err := pipe.Number(ctx, "notificationId")
	if err != nil {
		return nil, err
	}
	return nil, c.service.read(ctx.Request.Context(), guard.Current[model.User](ctx).ID, id)
}

func (c controller) readAll(ctx *gin.Context) (any, error) {
	return nil, c.service.readAll(ctx.Request.Context(), guard.Current[model.User](ctx).ID)
}
