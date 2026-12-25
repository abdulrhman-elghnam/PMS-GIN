package activity

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"app/source/database/model"
	"app/source/database/repository"
	"app/source/dependencies/guard"
	"app/source/dependencies/interceptor"
	"app/source/dependencies/pipe"
)

type controller struct{ service service }

func (c controller) mount(routes *gin.RouterGroup, guards guard.Guard) {
	routes.GET("/workspaces/:workspaceId/activity", guards.WorkspacePermission(model.PermissionWorkspaceManage),
		c.list("a.workspace_id", func(ctx *gin.Context) uuid.UUID { return guard.Current[model.Workspace](ctx).ID }))
	routes.GET("/projects/:projectId/activity", guards.ProjectPermission(model.PermissionProjectView),
		c.list("a.project_id", func(ctx *gin.Context) uuid.UUID { return guard.Current[model.Project](ctx).ID }))
	routes.GET("/tasks/:taskId/activity", guards.TaskPermission(model.PermissionProjectView),
		c.list("a.task_id", func(ctx *gin.Context) uuid.UUID { return guard.Current[model.Task](ctx).ID }))
}

func (c controller) list(column string, id func(*gin.Context) uuid.UUID) gin.HandlerFunc {
	return interceptor.Handle(http.StatusOK, func(ctx *gin.Context) (pipe.List[repository.Entry], error) {
		page, err := pipe.Query[pipe.Page](ctx)
		if err != nil {
			return pipe.List[repository.Entry]{}, err
		}
		return c.service.list(ctx.Request.Context(), column, id(ctx), page)
	})
}
