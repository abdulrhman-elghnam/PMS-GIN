package board

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"app/source/database/model"
	"app/source/dependencies/guard"
	"app/source/dependencies/interceptor"
	"app/source/dependencies/pipe"
	"app/source/language"
)

type controller struct{ service service }

func (c controller) mount(routes *gin.RouterGroup, guards guard.Guard) {
	routes.GET("/projects/:projectId/board", guards.ProjectPermission(model.PermissionProjectView), interceptor.Handle(http.StatusOK, c.read))
	routes.GET("/projects/:projectId/report", guards.LimitByUser("report", 20, time.Minute), guards.ProjectPermission(model.PermissionProjectView),
		interceptor.HandleFile(c.report))
	routes.POST("/projects/:projectId/columns", guards.ProjectPermission(model.PermissionProjectManage), interceptor.Handle(http.StatusCreated, c.create))

	column := routes.Group("/columns/:columnId", guards.ColumnPermission(model.PermissionProjectManage))
	column.PATCH("", interceptor.Handle(http.StatusOK, c.edit))
	column.DELETE("", interceptor.Handle(http.StatusNoContent, c.remove))
}

func (c controller) read(ctx *gin.Context) (board, error) {
	return c.service.read(ctx.Request.Context(), guard.Current[model.Project](ctx).ID)
}

func (c controller) report(ctx *gin.Context) (interceptor.File, error) {
	return c.service.report(ctx.Request.Context(), guard.Current[model.Project](ctx), language.Preferred(ctx))
}

func (c controller) create(ctx *gin.Context) (column, error) {
	body, err := pipe.Body[newColumn](ctx)
	if err != nil {
		return column{}, err
	}
	return c.service.create(ctx.Request.Context(), guard.Current[model.User](ctx), guard.Current[model.Project](ctx), body)
}

func (c controller) edit(ctx *gin.Context) (column, error) {
	row := guard.Current[model.BoardColumn](ctx)
	current := fields{pipe.Text(row.Name), row.Position, row.WIPLimit}
	edited, err := pipe.Patch(ctx, current)
	if err != nil {
		return column{}, err
	}
	return c.service.edit(ctx.Request.Context(), guard.Current[model.User](ctx), guard.Current[model.Project](ctx), row, current, edited)
}

func (c controller) remove(ctx *gin.Context) (any, error) {
	query, err := pipe.Query[removal](ctx)
	if err != nil {
		return nil, err
	}
	return nil, c.service.remove(ctx.Request.Context(), guard.Current[model.User](ctx), guard.Current[model.Project](ctx),
		guard.Current[model.BoardColumn](ctx), query.MoveTasksTo)
}
