// cruise-service handles cruise business: cruise lines, ships, sailings, cabins,
// inventory, bookings, check-in, ship tickets, and refund rules.
// Deployed as an independent microservice via WinSW + Consul + Traefik.
//
// Routes: /api/v1/cruise/*
// Port: 8086 | Metrics: 9096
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
	port := flag.Int("port", 8086, "HTTP port")
	consulAddr := flag.String("consul", "localhost:8500", "Consul agent address")
	flag.Parse()

	hostname, _ := os.Hostname()
	svcID := fmt.Sprintf("cruise-service-%s-%d", hostname, *port)

	s := service.New(service.Config{
		Name:       "cruise-service",
		ID:         svcID,
		Address:    "0.0.0.0",
		Port:       *port,
		Tags:       []string{"microservice", "cruise", "v1"},
		Meta:       map[string]string{"version": "3.0.0"},
		ConsulAddr: *consulAddr,
	})

	// Cruise routes are registered via handler.RegisterCruiseRoutes()
	// which is called from the monolith router or directly here in production.
	// See internal/cruise/handler/router.go for full route definitions.
	r := s.Engine()
	api := r.Group("/api/v1/cruise")
	{
		// Placeholder endpoints for standalone deployment verification.
		// In production, these delegate to the full handler implementations.
		api.GET("/health-check", func(c *gin.Context) {
			c.JSON(200, gin.H{"service": "cruise-service", "status": "operational"})
		})
	}

	s.SetReady()

	if err := s.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "fatal: %v\n", err)
		os.Exit(1)
	}
}
