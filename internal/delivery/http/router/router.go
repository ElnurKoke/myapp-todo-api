package router

import (
	"github.com/gin-gonic/gin"

	httphandler "todo/internal/delivery/http/handler"
	todousecase "todo/internal/usecase/todo"
)

func Register(engine *gin.Engine, service *todousecase.Service) {
	h := httphandler.NewTodoHandler(service)

	v1 := engine.Group("/api/v1")
	{
		v1.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{"status": "ok"})
		})

		v1.POST("/todos", h.Create)
		v1.GET("/todos", h.List)
		v1.GET("/todos/:id", h.Get)
		v1.PUT("/todos/:id", h.Update)
		v1.PATCH("/todos/:id/complete", h.Complete)
		v1.DELETE("/todos/:id", h.Delete)
	}
}
