package invitation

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

type controller struct {
	service service
	guards  guard.Guard
}

func (c controller) mount(routes *gin.RouterGroup) {
	routes.POST("/invitations/accept", interceptor.Handle(http.StatusOK, c.accept))

	invitations := routes.Group("/workspaces/:workspaceId/invitations", c.guards.WorkspacePermission(model.PermissionMemberManage))
	invitations.GET("", interceptor.Handle(http.StatusOK, c.list))
	invitations.POST("", c.guards.LimitByUser("invitation", 100, time.Hour), interceptor.Handle(http.StatusCreated, c.create))
	invitations.DELETE("/:invitationId", interceptor.Handle(http.StatusNoContent, c.cancel))
}

func (c controller) list(ctx *gin.Context) ([]invitation, error) {
	return c.service.list(ctx.Request.Context(), guard.Current[model.Workspace](ctx).ID)
}

func (c controller) create(ctx *gin.Context) (sent, error) {
	body, err := pipe.Body[newInvitation](ctx)
	if err != nil {
		return sent{}, err
	}
	workspace := guard.Current[model.Workspace](ctx)
	role, err := c.guards.RoleToGive(ctx, workspace.ID, body.RoleID)
	if err != nil {
		return sent{}, err
	}
	return c.service.create(ctx.Request.Context(), guard.Current[model.User](ctx), workspace, string(body.Email), role, language.Preferred(ctx))
}

func (c controller) cancel(ctx *gin.Context) (any, error) {
	id, err := pipe.UUID(ctx, "invitationId")
	if err != nil {
		return nil, err
	}
	return nil, c.service.cancel(ctx.Request.Context(), guard.Current[model.User](ctx), guard.Current[model.Workspace](ctx).ID, id)
}

func (c controller) accept(ctx *gin.Context) (accepted, error) {
	body, err := pipe.Body[acceptance](ctx)
	if err != nil {
		return accepted{}, err
	}
	return c.service.accept(ctx.Request.Context(), guard.Current[model.User](ctx), body.Token)
}
