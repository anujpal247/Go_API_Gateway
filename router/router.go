package router

import (
	"AuthInGo/controllers"

	"github.com/go-chi/chi/v5"
)

type Router interface {
	Register(r chi.Router)
}

func SetupRouter(userRouter Router, roleRouter Router, permissionRouter Router) *chi.Mux {
	chiRouter := chi.NewRouter()

	chiRouter.Get("/ping", controllers.PingHandler)

	userRouter.Register(chiRouter)

	roleRouter.Register(chiRouter)

	permissionRouter.Register(chiRouter)

	return chiRouter
}
