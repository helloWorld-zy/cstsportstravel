// marketing-service handles marketing operations: coupons, promotions, banners,
// recommendations, campaign pages, and analytics dashboards.
// Deployed as an independent microservice via WinSW + Consul + Traefik.
//
// Routes: /api/v1/marketing/* + /api/v1/analytics/*
// Port: 8087 | Metrics: 9097
//
// Constitution: CGO_ENABLED=0 static binary, Consul registration, /health + /ready probes.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/travel-booking/server/internal/shared/service"
)

func main() {
	port := flag.Int("port", 8087, "HTTP port")
	consulAddr := flag.String("consul", "localhost:8500", "Consul agent address")
	flag.Parse()

	hostname, _ := os.Hostname()
	svcID := fmt.Sprintf("marketing-service-%s-%d", hostname, *port)

	s := service.New(service.Config{
		Name:       "marketing-service",
		ID:         svcID,
		Address:    "0.0.0.0",
		Port:       *port,
		Tags:       []string{"microservice", "marketing", "analytics", "v1"},
		Meta:       map[string]string{"version": "3.0.0"},
		ConsulAddr: *consulAddr,
	})

	// Marketing routes are registered via handler.RegisterMarketingRoutes()
	// and handler.RegisterAnalyticsRoutes().
	// See internal/marketing/handler/router.go for full route definitions.
	r := s.Engine()
	api := r.Group("/api/v1")
	{
		// Marketing routes placeholder
		marketing := api.Group("/marketing")
		{
			marketing.GET("/health-check", func(c *gin.Context) {
				c.JSON(200, gin.H{"service": "marketing-service", "status": "operational"})
			})
		}
		// Analytics routes placeholder
		analytics := api.Group("/analytics")
		{
			analytics.GET("/health-check", func(c *gin.Context) {
				c.JSON(200, gin.H{"service": "marketing-service", "endpoint": "analytics", "status": "operational"})
			})
		}
	}

	s.SetReady()

	if err := s.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "fatal: %v\n", err)
		os.Exit(1)
	}
}
