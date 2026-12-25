package role

import (
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"

	"app/source/database/model"
	"app/source/dependencies/guard"
	"app/source/dependencies/interceptor"
	"app/source/dependencies/pipe"
	"app/source/language"
)

type controller struct{ service service }

func (c controller) mount(routes *gin.RouterGroup, guards guard.Guard) {
	member := guards.WorkspacePermission(guard.Membership)
	manager := guards.WorkspacePermission(model.PermissionWorkspaceManage)

	routes.GET("/permissions", interceptor.Handle(http.StatusOK, c.listPermissions))

	roles := routes.Group("/workspaces/:workspaceId/roles")
	roles.GET("", member, interceptor.Handle(http.StatusOK, c.list))
	roles.POST("", manager, interceptor.Handle(http.StatusCreated, c.create))
	roles.PATCH("/:roleId", manager, interceptor.Handle(http.StatusOK, c.edit))
	roles.DELETE("/:roleId", manager, interceptor.Handle(http.StatusNoContent, c.remove))
}

func (c controller) listPermissions(ctx *gin.Context) ([]permission, error) {
	return c.service.listPermissions(ctx.Request.Context(), language.Preferred(ctx))
}

func (c controller) list(ctx *gin.Context) ([]role, error) {
	return c.service.list(ctx.Request.Context(), guard.Current[model.Workspace](ctx).ID)
}

func (c controller) create(ctx *gin.Context) (role, error) {
	body, err := pipe.Body[fields](ctx)
	if err != nil {
		return role{}, err
	}
	if err := guard.MayGive(ctx, body.Permissions); err != nil {
		return role{}, err
	}
	return c.service.create(ctx.Request.Context(), guard.Current[model.User](ctx), guard.Current[model.Workspace](ctx).ID, body)
}

func (c controller) edit(ctx *gin.Context) (role, error) {
	id, err := pipe.UUID(ctx, "roleId")
	if err != nil {
		return role{}, err
	}
	workspaceID := guard.Current[model.Workspace](ctx).ID
	current, err := c.service.read(ctx.Request.Context(), workspaceID, id)
	if err != nil {
		return role{}, err
	}
	edited, err := pipe.Patch(ctx, current.fields())
	if err != nil {
		return role{}, err
	}

	slices.Sort(edited.Permissions)
	added := slices.DeleteFunc(slices.Clone(edited.Permissions), func(permission string) bool {
		return slices.Contains(current.Permissions, permission)
	})
	if err := guard.MayGive(ctx, added); err != nil {
		return role{}, err
	}
	return c.service.edit(ctx.Request.Context(), guard.Current[model.User](ctx), workspaceID, current, edited)
}

func (c controller) remove(ctx *gin.Context) (any, error) {
	id, err := pipe.UUID(ctx, "roleId")
	if err != nil {
		return nil, err
	}
	return nil, c.service.remove(ctx.Request.Context(), guard.Current[model.User](ctx), guard.Current[model.Workspace](ctx).ID, id)
}
