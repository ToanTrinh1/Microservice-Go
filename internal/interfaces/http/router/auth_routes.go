package router

import (
	"github.com/gin-gonic/gin"
	"github.com/gunk2/go-base/internal/interfaces/http/middleware"
)

// registerAuthRoutes configures auth-related routes
func (r *Router) registerAuthRoutes(public, protected *gin.RouterGroup) {
	authPublic := public.Group("/auth")
	authPublic.Use(middleware.RateLimitMiddleware(middleware.RateLimitAuth))
	{
		authPublic.POST("/register-otp", r.authController.RegisterOTP)
		authPublic.POST("/register", r.authController.Register)
		authPublic.POST("/login", r.authController.Login)
		authPublic.POST("/refresh-token", r.authController.RefreshToken)
		authPublic.POST("/verify-otp", r.authController.VerifyOTP)
		authPublic.POST("/set-password", r.authController.SetPassword)
	}

	authProtected := protected.Group("/auth")
	authProtected.Use(middleware.RateLimitByUser())
	{
		authProtected.POST("/logout", r.authController.Logout)
		authProtected.POST("/logout-all", r.authController.LogoutAll)
	}
}
