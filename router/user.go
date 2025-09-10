package router

import (
	"AuthInGo/controllers"
	"AuthInGo/middlewares"

	"github.com/go-chi/chi/v5"
)

type UserRouter struct {
	userController *controllers.UserController
}

func NewUserRouter(_userController *controllers.UserController) Router {
	return &UserRouter{
		userController: _userController,
	}
}

func (r *UserRouter) Register(router chi.Router) {
	router.With(middlewares.CreateUserRequestValidator).Post("/signup", r.userController.CreateUser)

	router.With(middlewares.LoginUserRequestValidator).Post("/login", r.userController.LoginUser)

	router.With(middlewares.JWTAuthMiddleware).Get("/profile", r.userController.GetUserById)

	router.Get("/users", r.userController.GetAllUser)

	router.With(middlewares.JWTAuthMiddleware).Delete("/users", r.userController.DeleteUserById)

}
