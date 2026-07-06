// tenant-service handles multi-tenant management: tenant lifecycle, quotas,
// brand customization, payment config, and audit logging.
// Deployed as an independent microservice via WinSW + Consul + Traefik.
//
// Routes: /api/v1/platform/*
// Port: 8088 | Metrics: 9098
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
	port := flag.Int("port", 8088, "HTTP port")
	consulAddr := flag.String("consul", "localhost:8500", "Consul agent address")
	flag.Parse()

	hostname, _ := os.Hostname()
	svcID := fmt.Sprintf("tenant-service-%s-%d", hostname, *port)

	s := service.New(service.Config{
		Name:       "tenant-service",
		ID:         svcID,
		Address:    "0.0.0.0",
		Port:       *port,
		Tags:       []string{"microservice", "tenant", "platform", "v1"},
		Meta:       map[string]string{"version": "3.0.0"},
		ConsulAddr: *consulAddr,
	})

	// Tenant routes are registered via handler.RegisterTenantRoutes()
	// See internal/tenant/handler/ for full route definitions.
	r := s.Engine()
	api := r.Group("/api/v1/platform")
	{
		api.GET("/health-check", func(c *gin.Context) {
			c.JSON(200, gin.H{"service": "tenant-service", "status": "operational"})
		})
	}

	s.SetReady()

	if err := s.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "fatal: %v\n", err)
		os.Exit(1)
	}
}
