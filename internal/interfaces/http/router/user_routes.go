package router

import (
	"github.com/gin-gonic/gin"
	"github.com/gunk2/go-base/internal/interfaces/http/middleware"
)

// registerUserRoutes configures user-related routes
func (r *Router) registerUserRoutes(public, protected *gin.RouterGroup) {
	userPublic := public.Group("/users")
	userPublic.Use(middleware.RateLimitMiddleware(middleware.RateLimitDefault))
	{
		userPublic.GET("/:id", r.userController.GetUserByID)
	}

	userProtected := protected.Group("/user")
	userProtected.Use(middleware.RateLimitByUser())
	{
		userProtected.GET("/profile", r.userController.GetProfile)
		userProtected.PUT("/profile", r.userController.UpdateProfile)
	}
}
