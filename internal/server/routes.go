package server

import (
	"net/http"

	"github.com/abed/blog/internal/handlers"
	"github.com/abed/blog/internal/services"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func (s Server) registerRoutes() http.Handler {
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"}, // Add your frontend URL
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowHeaders:     []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true, // Enable cookies/auth
	}))

	r.GET("/", handlers.HelloWorldHandler)
	r.GET("/ready", handlers.ReadyHanlder)
	r.GET("/healthz", handlers.HealthzHanlder)
	categoryService := services.NewCategoryService(s.db)
	categoryHandler := handlers.NewCategoryHandler(categoryService)

	r.POST("categories", categoryHandler.Create)
	// categories.GET("", categoryHandler.GetAll)
	// categories.GET("/:id", categoryHandler.GetByID)
	// categories.PUT("/:id", categoryHandler.Update)
	// categories.DELETE("/:id", categoryHandler.Delete)

	return r
}
