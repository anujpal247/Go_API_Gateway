package router

import (
	"AuthInGo/controllers"
	"AuthInGo/middlewares"

	"github.com/go-chi/chi/v5"
)

type RoleRouter struct {
	roleController *controllers.RoleController
}

func NewRoleRouter(_roleController *controllers.RoleController) Router {
	return &RoleRouter{
		roleController: _roleController,
	}
}

func (r *RoleRouter) Register(router chi.Router) {
	router.Get("/roles", r.roleController.GetAllRole)
	router.Get("/roles/{id}", r.roleController.GetRoleById)
	router.Get("/roles/name", r.roleController.GetRoleByName)

	router.With(middlewares.CreateRoleRequestValidator).Post("/roles", r.roleController.CreateRole)

	router.With(middlewares.UpdateRoleRequestValidator).Put("/roles/{id}", r.roleController.UpdateRoleById)

	router.Delete("/roles/{id}", r.roleController.DeleteRoleById)
}
