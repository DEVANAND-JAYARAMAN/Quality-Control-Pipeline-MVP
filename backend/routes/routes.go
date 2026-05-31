package routes

import (
	"net/http"

	"quality-control-pipeline-mvp/backend/services"

	"github.com/labstack/echo/v4"
)

type generateRequest struct {
	Count int `json:"count"`
}

type reviewPercentageRequest struct {
	Percentage int `json:"percentage"`
}

func RegisterRoutes(e *echo.Echo, pipeline *services.PipelineService) {
	e.POST("/generate", func(c echo.Context) error {
		request := generateRequest{Count: 100}
		if err := c.Bind(&request); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"message": "invalid request body"})
		}
		if request.Count <= 0 {
			request.Count = 100
		}

		pipeline.GenerateTasks(request.Count)
		return c.JSON(http.StatusOK, map[string]string{"message": "tasks generated"})
	})

	e.POST("/start", func(c echo.Context) error {
		started := pipeline.StartWorkers()
		if started {
			return c.JSON(http.StatusOK, map[string]string{"message": "workers started"})
		}
		return c.JSON(http.StatusOK, map[string]string{"message": "workers already running"})
	})

	e.GET("/tasks", func(c echo.Context) error {
		return c.JSON(http.StatusOK, pipeline.GetTasks())
	})

	e.POST("/review-percentage", func(c echo.Context) error {
		var request reviewPercentageRequest
		if err := c.Bind(&request); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"message": "invalid request body"})
		}

		if ok := pipeline.UpdateReviewPercentage(request.Percentage); !ok {
			return c.JSON(http.StatusBadRequest, map[string]string{"message": "percentage must be one of: 5, 10, 20, 30"})
		}
		return c.JSON(http.StatusOK, map[string]string{"message": "review percentage updated"})
	})

	e.GET("/stats", func(c echo.Context) error {
		return c.JSON(http.StatusOK, pipeline.GetStats())
	})
}
