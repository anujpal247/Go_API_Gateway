package app

import (
	"AuthInGo/controllers"
	"AuthInGo/db/repositories"
	"AuthInGo/router"
	"AuthInGo/services"
	"fmt"
	"net/http"
	"time"
)

type Config struct {
	Addr string
}

func NewConfig(addr string) *Config {
	return &Config{
		Addr: addr,
	}
}

type Application struct {
	Config  Config
	Storage *repositories.Storage
}

func NewApplication(cfg Config) *Application {
	return &Application{
		Config:  cfg,
		Storage: repositories.NewStorage(),
	}
}

func (app *Application) Run() error {

	ur := repositories.NewUserRepositoryImpl()
	us := services.NewUserServiceImpl(ur)
	uc := controllers.NewUserController(us)
	uRouter := router.NewUserRouter(uc)
	server := &http.Server{
		Addr:         app.Config.Addr,
		Handler:      router.SetupRouter(uRouter), // setup chi router
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	fmt.Println("Server is listing on port" + app.Config.Addr)

	return server.ListenAndServe()
}
