package services

import (
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/redis/go-redis/v9"
)

type HealthService struct {
	db          *sqlx.DB
	redisClient *redis.Client
}

func NewHealthService(db *sqlx.DB, redisClient *redis.Client) *HealthService {
	return &HealthService{
		db:          db,
		redisClient: redisClient,
	}
}

type HealthStatus struct {
	Status   string `json:"status"`
	Database string `json:"database"`
	Redis    string `json:"redis"`
}

func (s *HealthService) CheckHealth() *HealthStatus {
	health := &HealthStatus{
		Status: "healthy",
	}

	// Check database
	if err := s.db.Ping(); err != nil {
		health.Database = "unhealthy"
		health.Status = "unhealthy"
	} else {
		health.Database = "healthy"
	}

	// Check Redis
	ctx := context.Background()
	if _, err := s.redisClient.Ping(ctx).Result(); err != nil {
		health.Redis = "unhealthy"
		health.Status = "unhealthy"
	} else {
		health.Redis = "healthy"
	}

	return health
}