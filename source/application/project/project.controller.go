package project

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"app/source/database/model"
	"app/source/dependencies/guard"
	"app/source/dependencies/interceptor"
	"app/source/dependencies/pipe"
)

type controller struct {
	service service
	guards  guard.Guard
}

func (c controller) mount(routes *gin.RouterGroup) {
	inWorkspace := routes.Group("/workspaces/:workspaceId/projects")
	inWorkspace.GET("", c.guards.WorkspacePermission(guard.Membership), interceptor.Handle(http.StatusOK, c.list))
	inWorkspace.POST("", c.guards.WorkspacePermission(model.PermissionProjectCreate), interceptor.Handle(http.StatusCreated, c.create))

	viewer := c.guards.ProjectPermission(model.PermissionProjectView)
	manager := c.guards.ProjectPermission(model.PermissionProjectManage)
	project := routes.Group("/projects/:projectId")
	project.GET("", viewer, interceptor.Handle(http.StatusOK, c.read))
	project.PATCH("", manager, interceptor.Handle(http.StatusOK, c.edit))
	project.DELETE("", manager, interceptor.Handle(http.StatusNoContent, c.remove))
	project.GET("/access", viewer, interceptor.Handle(http.StatusOK, c.access))
	project.PUT("/members/:userId", manager, interceptor.Handle(http.StatusNoContent, c.setMember))
	project.DELETE("/members/:userId", manager, interceptor.Handle(http.StatusNoContent, c.removeMember))
	project.PUT("/teams/:teamId", manager, interceptor.Handle(http.StatusNoContent, c.setTeam))
	project.DELETE("/teams/:teamId", manager, interceptor.Handle(http.StatusNoContent, c.removeTeam))
}

func (c controller) list(ctx *gin.Context) ([]summary, error) {
	return c.service.list(ctx.Request.Context(), guard.Current[model.Workspace](ctx).ID, guard.Current[model.User](ctx).ID)
}

func (c controller) create(ctx *gin.Context) (summary, error) {
	body, err := pipe.Body[newProject](ctx)
	if err != nil {
		return summary{}, err
	}
	return c.service.create(ctx.Request.Context(), guard.Current[model.User](ctx), guard.Current[model.Workspace](ctx).ID, body)
}

func (c controller) read(ctx *gin.Context) (details, error) {
	return details{toSummary(guard.Current[model.Project](ctx)), guard.Current[guard.Permissions](ctx)}, nil
}

func (c controller) edit(ctx *gin.Context) (details, error) {
	project := guard.Current[model.Project](ctx)
	current := fields{project.Key, pipe.Text(project.Name), project.Description, project.ArchivedAt != nil}
	edited, err := pipe.Patch(ctx, current)
	if err != nil {
		return details{}, err
	}
	changed, err := c.service.edit(ctx.Request.Context(), guard.Current[model.User](ctx), project, current, edited)
	return details{changed, guard.Current[guard.Permissions](ctx)}, err
}

func (c controller) remove(ctx *gin.Context) (any, error) {
	return nil, c.service.remove(ctx.Request.Context(), guard.Current[model.User](ctx), guard.Current[model.Project](ctx))
}

func (c controller) access(ctx *gin.Context) (access, error) {
	return c.service.access(ctx.Request.Context(), guard.Current[model.Project](ctx))
}

func (c controller) setMember(ctx *gin.Context) (any, error) {
	userID, role, err := c.readRole(ctx, "userId")
	if err != nil {
		return nil, err
	}
	return nil, c.service.setMember(ctx.Request.Context(), guard.Current[model.User](ctx), guard.Current[model.Project](ctx), userID, role)
}

func (c controller) removeMember(ctx *gin.Context) (any, error) {
	userID, err := pipe.UUID(ctx, "userId")
	if err != nil {
		return nil, err
	}
	return nil, c.service.removeMember(ctx.Request.Context(), guard.Current[model.User](ctx), guard.Current[model.Project](ctx), userID)
}

func (c controller) setTeam(ctx *gin.Context) (any, error) {
	teamID, role, err := c.readRole(ctx, "teamId")
	if err != nil {
		return nil, err
	}
	return nil, c.service.setTeam(ctx.Request.Context(), guard.Current[model.User](ctx), guard.Current[model.Project](ctx), teamID, role)
}

func (c controller) removeTeam(ctx *gin.Context) (any, error) {
	teamID, err := pipe.UUID(ctx, "teamId")
	if err != nil {
		return nil, err
	}
	return nil, c.service.removeTeam(ctx.Request.Context(), guard.Current[model.User](ctx), guard.Current[model.Project](ctx), teamID)
}

func (c controller) readRole(ctx *gin.Context, parameter string) (uuid.UUID, model.Role, error) {
	id, err := pipe.UUID(ctx, parameter)
	if err != nil {
		return id, model.Role{}, err
	}
	body, err := pipe.Body[roleChange](ctx)
	if err != nil {
		return id, model.Role{}, err
	}
	role, err := c.guards.RoleToGive(ctx, guard.Current[model.Project](ctx).WorkspaceID, body.RoleID)
	return id, role, err
}
