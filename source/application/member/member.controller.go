package member

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"app/source/database/model"
	"app/source/dependencies/exception"
	"app/source/dependencies/guard"
	"app/source/dependencies/interceptor"
	"app/source/dependencies/pipe"
	"app/source/language"
)

type controller struct {
	service service
	guards  guard.Guard
}

func (c controller) mount(members *gin.RouterGroup) {
	anyone := c.guards.WorkspacePermission(guard.Membership)
	manager := c.guards.WorkspacePermission(model.PermissionMemberManage)

	members.GET("", anyone, interceptor.Handle(http.StatusOK, c.list))
	members.PATCH("/:userId", manager, interceptor.Handle(http.StatusOK, c.changeRole))
	members.DELETE("/:userId", anyone, interceptor.Handle(http.StatusNoContent, c.remove))
}

func (c controller) list(ctx *gin.Context) ([]member, error) {
	return c.service.list(ctx.Request.Context(), guard.Current[model.Workspace](ctx).ID)
}

func (c controller) changeRole(ctx *gin.Context) (member, error) {
	userID, err := pipe.UUID(ctx, "userId")
	if err != nil {
		return member{}, err
	}
	body, err := pipe.Body[roleChange](ctx)
	if err != nil {
		return member{}, err
	}
	workspaceID := guard.Current[model.Workspace](ctx).ID
	role, err := c.guards.RoleToGive(ctx, workspaceID, body.RoleID)
	if err != nil {
		return member{}, err
	}
	return c.service.changeRole(ctx.Request.Context(), guard.Current[model.User](ctx), workspaceID, userID, role)
}

func (c controller) remove(ctx *gin.Context) (any, error) {
	userID, err := pipe.UUID(ctx, "userId")
	if err != nil {
		return nil, err
	}
	actor := guard.Current[model.User](ctx)
	if userID != actor.ID && !guard.Current[guard.Permissions](ctx).Has(model.PermissionMemberManage) {
		return nil, exception.Forbidden(language.CannotRemoveOthers)
	}
	return nil, c.service.remove(ctx.Request.Context(), actor, guard.Current[model.Workspace](ctx).ID, userID)
}
