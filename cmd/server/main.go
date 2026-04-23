package main

import (
	"github.com/gin-gonic/gin"
	_ "github.com/gunk2/go-base/cmd/swag/docs"
	"github.com/gunk2/go-base/internal/initialize"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

var pingCounter = prometheus.NewCounter(prometheus.CounterOpts{
	Name: "ping_requests_total",
	Help: "Total number of ping requests",
})

func ping(c *gin.Context) {
	pingCounter.Inc()
	c.JSON(200, gin.H{
		"message": "pong",
	})
}

// @title           Swagger go-base API
// @version         1.0.0
// @description     This is a sample server celler server.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8002
// @BasePath  /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

func main() {
	r, _ := initialize.Run()
	prometheus.MustRegister(pingCounter)
	r.GET("/ping", ping)
	// Swagger docs
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	// Prometheus metrics
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))
	r.Run(":8002")
}
