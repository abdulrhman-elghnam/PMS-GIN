package workspace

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

func (c controller) mount(workspaces *gin.RouterGroup, guards guard.Guard) {
	member := guards.WorkspacePermission(guard.Membership)
	manager := guards.WorkspacePermission(model.PermissionWorkspaceManage)

	workspaces.GET("", interceptor.Handle(http.StatusOK, c.list))
	workspaces.POST("", guards.LimitByUser("workspace", 10, time.Hour), interceptor.Handle(http.StatusCreated, c.create))
	workspaces.GET("/:workspaceId", member, interceptor.Handle(http.StatusOK, c.read))
	workspaces.PATCH("/:workspaceId", manager, interceptor.Handle(http.StatusOK, c.edit))
	workspaces.DELETE("/:workspaceId", guards.WorkspaceOwner, interceptor.Handle(http.StatusNoContent, c.remove))
	workspaces.PUT("/:workspaceId/owner", guards.WorkspaceOwner, interceptor.Handle(http.StatusNoContent, c.transfer))
}

func (c controller) list(ctx *gin.Context) ([]summary, error) {
	return c.service.list(ctx.Request.Context(), guard.Current[model.User](ctx).ID)
}

func (c controller) create(ctx *gin.Context) (summary, error) {
	body, err := pipe.Body[fields](ctx)
	if err != nil {
		return summary{}, err
	}
	return c.service.create(ctx.Request.Context(), guard.Current[model.User](ctx), body)
}

func (c controller) read(ctx *gin.Context) (details, error) {
	found, err := c.service.read(ctx.Request.Context(), guard.Current[model.Workspace](ctx).ID, guard.Current[model.User](ctx).ID)
	return details{found, guard.Current[guard.Permissions](ctx)}, err
}

func (c controller) edit(ctx *gin.Context) (details, error) {
	workspace := guard.Current[model.Workspace](ctx)
	current := fields{pipe.Text(workspace.Name), workspace.Slug}
	edited, err := pipe.Patch(ctx, current)
	if err != nil {
		return details{}, err
	}
	changed, err := c.service.edit(ctx.Request.Context(), guard.Current[model.User](ctx), workspace.ID, current, edited)
	return details{changed, guard.Current[guard.Permissions](ctx)}, err
}

func (c controller) remove(ctx *gin.Context) (any, error) {
	return nil, c.service.remove(ctx.Request.Context(), guard.Current[model.Workspace](ctx).ID)
}

func (c controller) transfer(ctx *gin.Context) (any, error) {
	body, err := pipe.Body[transfer](ctx)
	if err != nil {
		return nil, err
	}
	return nil, c.service.transfer(ctx.Request.Context(), guard.Current[model.User](ctx), guard.Current[model.Workspace](ctx).ID, body.UserID)
}
