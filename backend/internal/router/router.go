package router

import (
	"github.com/gin-gonic/gin"
	"github.com/verdict/backend/internal/handlers"
	"github.com/verdict/backend/internal/middleware"
)

func Setup(h *handlers.Handler, frontendURL string) *gin.Engine {
	r := gin.Default()

	// Middleware
	r.Use(middleware.CORS(frontendURL))

	// Health check
	r.GET("/api/health", h.HealthCheck)

	// API routes
	api := r.Group("/api")
	{
		// Handle management
		api.POST("/handle", h.LinkHandle)

		// Roadmap & problems
		api.GET("/roadmap", h.GetRoadmap)
		api.GET("/topics/:slug", h.GetTopicProblems)

		// Progress
		api.POST("/progress/sync", h.SyncProgress)

		// Dashboard
		api.GET("/dashboard", h.GetDashboard)
	}

	return r
}
