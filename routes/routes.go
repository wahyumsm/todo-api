package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/username/todo-api/controllers"
	"github.com/username/todo-api/middlewares"
	"gorm.io/gorm"
)

func SetupRoutes(db *gorm.DB) {
	r := gin.Default()

	r.POST("/login", controllers.Login)

	auth := r.Group("/")
	auth.Use(middlewares.JWTAuthMiddleware())
	{
		auth.POST("/tasks", func(c *gin.Context) { controllers.CreateTask(c, db) })
		auth.GET("/tasks", func(c *gin.Context) { controllers.GetTasks(c, db) })
		auth.GET("/tasks/:id", func(c *gin.Context) { controllers.GetTask(c, db) })
		auth.PUT("/tasks/:id", func(c *gin.Context) { controllers.UpdateTask(c, db) })
		auth.DELETE("/tasks/:id", func(c *gin.Context) { controllers.DeleteTask(c, db) })
		auth.PATCH("/tasks/:id/done", func(c *gin.Context) { controllers.MarkDone(c, db) })
	}

	r.Run(":8080")
}
