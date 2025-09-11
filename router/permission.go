package router

import (
	"AuthInGo/controllers"
	"AuthInGo/middlewares"

	"github.com/go-chi/chi/v5"
)

type PermissionRouter struct {
	permissionController *controllers.PermissionController
}

func NewPermissionRouter(_permissionController *controllers.PermissionController) Router {
	return &PermissionRouter{
		permissionController: _permissionController,
	}
}

func (p *PermissionRouter) Register(router chi.Router) {
	router.Get("/permissions", p.permissionController.GetAllPermission)
	router.Get("/permissions/{id}", p.permissionController.GetPermissionById)
	router.Get("/permissions/name", p.permissionController.GetPermissionByName)

	router.With(middlewares.CreatePermissionRequestValidator).Post("/permissions", p.permissionController.CreatePermission)

	router.With(middlewares.UpdatePermissionRequestValidator).Put("/permissions/{id}", p.permissionController.UpdatePermission)

	router.Delete("/permissions/{id}", p.permissionController.DeletePermissionById)
}
