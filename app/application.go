package app

import (
	"AuthInGo/config/db"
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
	Config Config
}

func NewApplication(cfg Config) *Application {
	return &Application{
		Config: cfg,
	}
}

func (app *Application) Run() error {

	db, err := db.SetupDB()
	if err != nil {
		fmt.Println("Error connecting to database", err)
		return err
	}

	ur := repositories.NewUserRepositoryImpl(db)
	us := services.NewUserServiceImpl(ur)
	uc := controllers.NewUserController(us)
	uRouter := router.NewUserRouter(uc)

	rr := repositories.NewRoleRepositoryImpl(db)
	rs := services.NewRoleServiceImpl(rr)
	rc := controllers.NewRoleController(rs)
	rRouter := router.NewRoleRouter(rc)

	prr := repositories.NewPermissionRepositoryImpl(db)
	prs := services.NewPermissionServiceImpl(prr)
	prc := controllers.NewPermissionController(prs)
	pRouter := router.NewPermissionRouter(prc)

	server := &http.Server{
		Addr:         app.Config.Addr,
		Handler:      router.SetupRouter(uRouter, rRouter, pRouter), // setup chi router
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	fmt.Println("Server is listing on port" + app.Config.Addr)

	return server.ListenAndServe()
}
