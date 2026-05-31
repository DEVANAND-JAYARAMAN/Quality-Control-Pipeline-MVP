package main

import (
	"log"

	"quality-control-pipeline-mvp/backend/routes"
	"quality-control-pipeline-mvp/backend/services"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	pipeline := services.NewPipelineService()
	routes.RegisterRoutes(e, pipeline)

	log.Println("backend running on http://localhost:8080")
	if err := e.Start(":8080"); err != nil {
		log.Fatal(err)
	}
}
