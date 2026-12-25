package team

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"app/source/database/model"
	"app/source/dependencies/guard"
	"app/source/dependencies/interceptor"
	"app/source/dependencies/pipe"
)

type controller struct{ service service }

func (c controller) mount(routes *gin.RouterGroup, guards guard.Guard) {
	inWorkspace := routes.Group("/workspaces/:workspaceId/teams")
	inWorkspace.GET("", guards.WorkspacePermission(guard.Membership), interceptor.Handle(http.StatusOK, c.list))
	inWorkspace.POST("", guards.WorkspacePermission(model.PermissionTeamManage), interceptor.Handle(http.StatusCreated, c.create))

	member := guards.TeamPermission(guard.Membership)
	manager := guards.TeamPermission(model.PermissionTeamManage)
	team := routes.Group("/teams/:teamId")
	team.GET("", member, interceptor.Handle(http.StatusOK, c.read))
	team.PATCH("", manager, interceptor.Handle(http.StatusOK, c.edit))
	team.DELETE("", manager, interceptor.Handle(http.StatusNoContent, c.remove))
	team.PUT("/members/:userId", manager, interceptor.Handle(http.StatusNoContent, c.addMember))
	team.DELETE("/members/:userId", manager, interceptor.Handle(http.StatusNoContent, c.removeMember))
}

func (c controller) list(ctx *gin.Context) ([]summary, error) {
	return c.service.list(ctx.Request.Context(), guard.Current[model.Workspace](ctx).ID)
}

func (c controller) create(ctx *gin.Context) (details, error) {
	body, err := pipe.Body[fields](ctx)
	if err != nil {
		return details{}, err
	}
	return c.service.create(ctx.Request.Context(), guard.Current[model.User](ctx), guard.Current[model.Workspace](ctx).ID, body)
}

func (c controller) read(ctx *gin.Context) (details, error) {
	return c.service.read(ctx.Request.Context(), guard.Current[model.Team](ctx).ID)
}

func (c controller) edit(ctx *gin.Context) (details, error) {
	team := guard.Current[model.Team](ctx)
	current := fields{pipe.Text(team.Name)}
	edited, err := pipe.Patch(ctx, current)
	if err != nil {
		return details{}, err
	}
	return c.service.edit(ctx.Request.Context(), guard.Current[model.User](ctx), team, current, edited)
}

func (c controller) remove(ctx *gin.Context) (any, error) {
	return nil, c.service.remove(ctx.Request.Context(), guard.Current[model.User](ctx), guard.Current[model.Team](ctx))
}

func (c controller) addMember(ctx *gin.Context) (any, error) {
	userID, err := pipe.UUID(ctx, "userId")
	if err != nil {
		return nil, err
	}
	return nil, c.service.addMember(ctx.Request.Context(), guard.Current[model.User](ctx), guard.Current[model.Team](ctx), userID)
}

func (c controller) removeMember(ctx *gin.Context) (any, error) {
	userID, err := pipe.UUID(ctx, "userId")
	if err != nil {
		return nil, err
	}
	return nil, c.service.removeMember(ctx.Request.Context(), guard.Current[model.User](ctx), guard.Current[model.Team](ctx), userID)
}
