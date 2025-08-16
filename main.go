package main

import (
	"AuthInGo/app"
	"AuthInGo/config/env"
)

func main() {
	env.Load()
	port := env.GetString("PORT", ":8080")
	cfg := app.NewConfig(port)
	app := app.NewApplication(*cfg)

	app.Run()
}
