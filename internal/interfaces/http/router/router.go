package router

import (
	"github.com/gin-gonic/gin"
	"github.com/gunk2/go-base/internal/interfaces/http/controller"
	"github.com/gunk2/go-base/internal/interfaces/http/middleware"
)

// Router sets up all HTTP routes
type Router struct {
	engine           *gin.Engine
	authController   *controller.AuthController
	userController   *controller.UserController
	ticketController *controller.TicketController
	authMiddleware   *middleware.AuthMiddleware
}

// NewRouter creates a new router
func NewRouter(
	engine *gin.Engine,
	authController *controller.AuthController,
	userController *controller.UserController,
	ticketController *controller.TicketController,
	authMiddleware *middleware.AuthMiddleware,
) *Router {
	return &Router{
		engine:           engine,
		authController:   authController,
		userController:   userController,
		ticketController: ticketController,
		authMiddleware:   authMiddleware,
	}
}

// Setup configures all routes
func (r *Router) Setup() {
	// API v1 group
	v1 := r.engine.Group("/api/v1")
	publicV1 := v1.Group("")
	protectedV1 := v1.Group("")
	protectedV1.Use(r.authMiddleware.Authenticate())

	// Domain-specific route registrars (split per feature file)
	r.registerAuthRoutes(publicV1, protectedV1)
	r.registerUserRoutes(publicV1, protectedV1)
	r.registerTicketRoutes(publicV1)

	// Cloud-door compatibility group: /api/auth/*
	compat := r.engine.Group("/api")
	compatPublic := compat.Group("")
	compatProtected := compat.Group("")
	compatProtected.Use(r.authMiddleware.Authenticate())
	r.registerAuthRoutes(compatPublic, compatProtected)
}

// Engine returns the underlying gin engine
func (r *Router) Engine() *gin.Engine {
	return r.engine
}
