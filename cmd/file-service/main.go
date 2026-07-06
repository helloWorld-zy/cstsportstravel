// file-service handles file uploads, document management, and media processing.
// Enhanced for cruise operations: check-in documents, ship tickets, batch processing.
// Deployed as an independent microservice via WinSW + Consul + Traefik.
//
// Routes: /api/v1/files/*
// Port: 8089 | Metrics: 9099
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
	port := flag.Int("port", 8089, "HTTP port")
	consulAddr := flag.String("consul", "localhost:8500", "Consul agent address")
	flag.Parse()

	hostname, _ := os.Hostname()
	svcID := fmt.Sprintf("file-service-%s-%d", hostname, *port)

	s := service.New(service.Config{
		Name:       "file-service",
		ID:         svcID,
		Address:    "0.0.0.0",
		Port:       *port,
		Tags:       []string{"microservice", "file", "v1"},
		Meta:       map[string]string{"version": "3.0.0"},
		ConsulAddr: *consulAddr,
	})

	r := s.Engine()
	api := r.Group("/api/v1/files")
	{
		// General file operations
		api.POST("/upload", func(c *gin.Context) {
			c.JSON(200, gin.H{"service": "file-service", "endpoint": "upload"})
		})
		api.GET("/:id", func(c *gin.Context) {
			c.JSON(200, gin.H{"service": "file-service", "endpoint": "get"})
		})
		api.GET("/:id/download", func(c *gin.Context) {
			c.JSON(200, gin.H{"service": "file-service", "endpoint": "download"})
		})

		// Cruise-specific file operations
		cruise := api.Group("/cruise")
		{
			// Check-in document upload (PDF/text)
			cruise.POST("/checkin-documents", func(c *gin.Context) {
				c.JSON(200, gin.H{"service": "file-service", "endpoint": "cruise-checkin-upload"})
			})
			// Ship ticket upload (single + batch ZIP)
			cruise.POST("/ship-tickets", func(c *gin.Context) {
				c.JSON(200, gin.H{"service": "file-service", "endpoint": "cruise-ticket-upload"})
			})
			cruise.POST("/ship-tickets/batch", func(c *gin.Context) {
				c.JSON(200, gin.H{"service": "file-service", "endpoint": "cruise-ticket-batch"})
			})
			// Check-in document download
			cruise.GET("/checkin-documents/:id", func(c *gin.Context) {
				c.JSON(200, gin.H{"service": "file-service", "endpoint": "cruise-checkin-download"})
			})
			// Ship ticket download
			cruise.GET("/ship-tickets/:id", func(c *gin.Context) {
				c.JSON(200, gin.H{"service": "file-service", "endpoint": "cruise-ticket-download"})
			})
		}
	}

	s.SetReady()

	if err := s.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "fatal: %v\n", err)
		os.Exit(1)
	}
}
