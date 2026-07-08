// distribution-service handles the two-level distribution system:
// distributor management, commission calculation, promotion links, and withdrawals.
// Deployed as an independent microservice via WinSW + Consul + Traefik.
//
// Port: 8085 | Tags: microservice, distribution, v2
//
// Constitution: CGO_ENABLED=0 static binary, Consul registration, /health + /ready probes,
// JWT RS256, AES-256-GCM field encryption, TLS 1.3 for external traffic.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/hibiken/asynq"
	"go.uber.org/zap"

	"github.com/travel-booking/server/internal/common/cache"
	"github.com/travel-booking/server/internal/common/config"
	"github.com/travel-booking/server/internal/common/database"
	"github.com/travel-booking/server/internal/common/logger"
	"github.com/travel-booking/server/internal/common/middleware"
	distributionhandler "github.com/travel-booking/server/internal/distribution/handler"
	paymentrepository "github.com/travel-booking/server/internal/payment/repository"
	"github.com/travel-booking/server/internal/shared/encryption"
	"github.com/travel-booking/server/internal/shared/service"
)

func main() {
	configPath := flag.String("config", "", "path to config file")
	port := flag.Int("port", 8085, "HTTP port")
	consulAddr := flag.String("consul", "localhost:8500", "Consul agent address")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load config: %v\n", err)
		os.Exit(1)
	}

	log, err := logger.New(cfg.Log)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to init logger: %v\n", err)
		os.Exit(1)
	}
	defer log.Sync()

	log.Info("starting distribution-service", zap.Int("port", *port))

	db, err := database.NewPostgres(cfg.Database)
	if err != nil {
		log.Fatal("failed to connect database", zap.Error(err))
	}
	sqlDB, _ := db.DB()
	defer sqlDB.Close()
	log.Info("database connected")

	rdb, err := cache.NewRedis(cfg.Redis)
	if err != nil {
		log.Fatal("failed to connect redis", zap.Error(err))
	}
	defer rdb.Close()
	log.Info("redis connected")

	asynqClient := asynq.NewClient(asynq.RedisClientOpt{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	defer asynqClient.Close()
	log.Info("asynq client connected")

	_ = asynqClient // reserved for future distribution scheduled tasks

	tokenRevoker := middleware.NewRedisTokenRevoker(rdb.Client())
	jwtManager, err := middleware.NewJWTManager(cfg.JWT, tokenRevoker)
	if err != nil {
		log.Fatal("failed to init JWT manager", zap.Error(err))
	}
	log.Info("JWT manager initialized")

	var enc *encryption.Encryptor
	if cfg.Encryption.Key != "" {
		e, err := encryption.NewEncryptor(cfg.Encryption.Key)
		if err != nil {
			log.Warn("encryption not configured", zap.Error(err))
		} else {
			enc = e
			log.Info("encryption initialized")
		}
	} else {
		log.Warn("encryption key not set, sensitive field operations will fail")
	}

	payRepo := paymentrepository.NewPaymentRepository(db, log)

	hostname, _ := os.Hostname()
	svcID := fmt.Sprintf("distribution-service-%s-%d", hostname, *port)

	s := service.New(service.Config{
		Name:       "distribution-service",
		ID:         svcID,
		Address:    "0.0.0.0",
		Port:       *port,
		Tags:       []string{"microservice", "distribution", "v2"},
		Meta:       map[string]string{"version": "2.0.0"},
		ConsulAddr: *consulAddr,
	})

	r := s.Engine()
	api := r.Group("/api")
	{
		v2 := api.Group("/v2")
		distributionhandler.RegisterDistributionRoutes(v2, db, jwtAdapter{jwtManager}, enc, log, payRepo)
	}

	s.SetReady()

	if err := s.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "fatal: %v\n", err)
		os.Exit(1)
	}
}

// jwtAdapter adapts internal/common/middleware.JWTManager to the
// internal/shared/middleware.JWTValidator interface expected by
// distributionhandler.RegisterDistributionRoutes.
type jwtAdapter struct {
	jwtManager *middleware.JWTManager
}

func (a jwtAdapter) ValidateToken(token string) (map[string]interface{}, error) {
	claims, err := a.jwtManager.ValidateToken(token)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"user_id":   float64(claims.UserID),
		"user_type": claims.UserType,
		"tenant_id": float64(claims.TenantID),
	}, nil
}
