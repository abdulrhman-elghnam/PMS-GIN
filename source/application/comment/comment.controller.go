package comment

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"app/source/database/model"
	"app/source/dependencies/exception"
	"app/source/dependencies/guard"
	"app/source/dependencies/interceptor"
	"app/source/dependencies/pipe"
	"app/source/language"
)

type controller struct{ service service }

func (c controller) mount(routes *gin.RouterGroup, guards guard.Guard) {
	onTask := routes.Group("/tasks/:taskId/comments")
	onTask.GET("", guards.TaskPermission(model.PermissionProjectView), interceptor.Handle(http.StatusOK, c.list))
	onTask.POST("", guards.LimitByUser("comment", 30, time.Minute), guards.TaskPermission(model.PermissionCommentCreate),
		interceptor.Handle(http.StatusCreated, c.create))

	one := routes.Group("/comments/:commentId", guards.CommentPermission(model.PermissionProjectView))
	one.PATCH("", interceptor.Handle(http.StatusOK, c.edit))
	one.DELETE("", interceptor.Handle(http.StatusNoContent, c.remove))
}

func (c controller) list(ctx *gin.Context) (pipe.List[comment], error) {
	page, err := pipe.Query[pipe.Page](ctx)
	if err != nil {
		return pipe.List[comment]{}, err
	}
	return c.service.list(ctx.Request.Context(), guard.Current[model.Task](ctx).ID, page)
}

func (c controller) create(ctx *gin.Context) (comment, error) {
	body, err := pipe.Body[newComment](ctx)
	if err != nil {
		return comment{}, err
	}
	return c.service.create(ctx.Request.Context(), guard.Current[model.User](ctx), guard.Current[model.Task](ctx), body)
}

func (c controller) edit(ctx *gin.Context) (comment, error) {
	row := guard.Current[model.TaskComment](ctx)
	if !wrote(ctx, row) {
		return comment{}, exception.Forbidden(language.CommentAuthorOnly)
	}
	body, err := pipe.Body[fields](ctx)
	if err != nil {
		return comment{}, err
	}
	return c.service.edit(ctx.Request.Context(), guard.Current[model.User](ctx), guard.Current[model.Task](ctx), row, body)
}

func (c controller) remove(ctx *gin.Context) (any, error) {
	row := guard.Current[model.TaskComment](ctx)
	if !wrote(ctx, row) && !guard.Current[guard.Permissions](ctx).Has(model.PermissionProjectManage) {
		return nil, exception.Forbidden(language.CommentAuthorOrManagerOnly)
	}
	return nil, c.service.remove(ctx.Request.Context(), guard.Current[model.User](ctx), guard.Current[model.Task](ctx), row)
}

func wrote(ctx *gin.Context, row model.TaskComment) bool {
	return row.AuthorID != nil && *row.AuthorID == guard.Current[model.User](ctx).ID
}
