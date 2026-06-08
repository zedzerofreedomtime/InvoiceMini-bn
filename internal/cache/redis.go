package cache

import (
	"github.com/redis/go-redis/v9"
	"github.com/zedzerofreedomtime/InvoiceMini-bn/internal/config"
)

func NewRedisClient(cfg config.Config) *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})
}
