package router

import (
	"github.com/gin-gonic/gin"
	"github.com/gunk2/go-base/internal/interfaces/http/controller"
	"github.com/gunk2/go-base/internal/interfaces/http/middleware"
)

// Router sets up all HTTP routes
type Router struct {
	engine         *gin.Engine
	authController *controller.AuthController
	authMiddleware *middleware.AuthMiddleware
}

// NewRouter creates a new router
func NewRouter(
	engine *gin.Engine,
	authController *controller.AuthController,
	authMiddleware *middleware.AuthMiddleware,
) *Router {
	return &Router{
		engine:         engine,
		authController: authController,
		authMiddleware: authMiddleware,
	}
}

// Setup configures all routes
func (r *Router) Setup() {
	// Auth-only mode: this service only exposes /api/auth/* APIs.
	api := r.engine.Group("/api")
	public := api.Group("")
	protected := api.Group("")
	protected.Use(r.authMiddleware.Authenticate())
	r.registerAuthRoutes(public, protected)
}

// Engine returns the underlying gin engine
func (r *Router) Engine() *gin.Engine {
	return r.engine
}
