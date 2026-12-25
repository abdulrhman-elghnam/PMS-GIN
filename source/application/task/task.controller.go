package task

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"app/source/database/model"
	"app/source/database/repository"
	"app/source/dependencies/guard"
	"app/source/dependencies/interceptor"
	"app/source/dependencies/pipe"
)

type controller struct{ service service }

func (c controller) mount(routes *gin.RouterGroup, guards guard.Guard) {
	routes.GET("/me/tasks", interceptor.Handle(http.StatusOK, c.listMine))

	inProject := routes.Group("/projects/:projectId/tasks")
	inProject.GET("", guards.ProjectPermission(model.PermissionProjectView), interceptor.Handle(http.StatusOK, c.list))
	inProject.POST("", guards.ProjectPermission(model.PermissionTaskCreate), interceptor.Handle(http.StatusCreated, c.create))

	editor := guards.TaskPermission(model.PermissionTaskUpdate)
	task := routes.Group("/tasks/:taskId")
	task.GET("", guards.TaskPermission(model.PermissionProjectView), interceptor.Handle(http.StatusOK, c.read))
	task.PATCH("", editor, interceptor.Handle(http.StatusOK, c.edit))
	task.DELETE("", guards.TaskPermission(model.PermissionTaskDelete), interceptor.Handle(http.StatusNoContent, c.remove))
	task.PATCH("/move", editor, interceptor.Handle(http.StatusOK, c.move))
	task.PUT("/assignees/:userId", editor, interceptor.Handle(http.StatusNoContent, c.assign))
	task.DELETE("/assignees/:userId", editor, interceptor.Handle(http.StatusNoContent, c.unassign))
}

func (c controller) listMine(ctx *gin.Context) (pipe.List[assignedTask], error) {
	filter, err := pipe.Query[myFilters](ctx)
	if err != nil {
		return pipe.List[assignedTask]{}, err
	}
	page, err := pipe.Query[pipe.Page](ctx)
	if err != nil {
		return pipe.List[assignedTask]{}, err
	}
	return c.service.listMine(ctx.Request.Context(), guard.Current[model.User](ctx).ID, filter, page)
}

func (c controller) list(ctx *gin.Context) (pipe.List[repository.Card], error) {
	filter, err := pipe.Query[filters](ctx)
	if err != nil {
		return pipe.List[repository.Card]{}, err
	}
	page, err := pipe.Query[pipe.Page](ctx)
	if err != nil {
		return pipe.List[repository.Card]{}, err
	}
	return c.service.list(ctx.Request.Context(), guard.Current[model.Project](ctx).ID, filter, page)
}

func (c controller) create(ctx *gin.Context) (details, error) {
	body, err := pipe.Patch(ctx, newTask{fields: fields{Priority: model.PriorityNone}})
	if err != nil {
		return details{}, err
	}
	return c.service.create(ctx.Request.Context(), guard.Current[model.User](ctx), guard.Current[model.Project](ctx), body)
}

func (c controller) read(ctx *gin.Context) (details, error) {
	return c.service.read(ctx.Request.Context(), guard.Current[model.Task](ctx).ID)
}

func (c controller) edit(ctx *gin.Context) (details, error) {
	task := guard.Current[model.Task](ctx)
	body, err := pipe.Patch(ctx, edit{fields: editable(task)})
	if err != nil {
		return details{}, err
	}
	return c.service.edit(ctx.Request.Context(), guard.Current[model.User](ctx), task, body)
}

func (c controller) remove(ctx *gin.Context) (any, error) {
	return nil, c.service.remove(ctx.Request.Context(), guard.Current[model.User](ctx), guard.Current[model.Task](ctx))
}

func (c controller) move(ctx *gin.Context) (details, error) {
	body, err := pipe.Body[move](ctx)
	if err != nil {
		return details{}, err
	}
	return c.service.move(ctx.Request.Context(), guard.Current[model.User](ctx), guard.Current[model.Task](ctx), body)
}

func (c controller) assign(ctx *gin.Context) (any, error) {
	userID, err := pipe.UUID(ctx, "userId")
	if err != nil {
		return nil, err
	}
	return nil, c.service.assign(ctx.Request.Context(), guard.Current[model.User](ctx), guard.Current[model.Task](ctx), userID)
}

func (c controller) unassign(ctx *gin.Context) (any, error) {
	userID, err := pipe.UUID(ctx, "userId")
	if err != nil {
		return nil, err
	}
	return nil, c.service.unassign(ctx.Request.Context(), guard.Current[model.User](ctx), guard.Current[model.Task](ctx), userID)
}
