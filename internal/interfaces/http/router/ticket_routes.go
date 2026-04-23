package router

import (
	"github.com/gin-gonic/gin"
	"github.com/gunk2/go-base/internal/interfaces/http/middleware"
)

// registerTicketRoutes configures ticket-related routes
func (r *Router) registerTicketRoutes(public *gin.RouterGroup) {
	tickets := public.Group("/tickets")
	tickets.Use(middleware.RateLimitMiddleware(middleware.RateLimitDefault))
	{
		tickets.GET("/:id", r.ticketController.GetTicket)
		tickets.GET("/:id/detail", r.ticketController.GetTicketDetail)
	}
}
