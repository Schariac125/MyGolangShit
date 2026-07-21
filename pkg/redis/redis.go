package redis

import (
	"fmt"
	"log"

	goredis "github.com/go-redis/redis"
	"lab3/pkg/global"
)

type Config struct {
	Addr     string
	Password string
	DB       int
}

func InitRedis(cfg Config) {
	client := goredis.NewClient(&goredis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	if _, err := client.Ping().Result(); err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}

	global.RedisClient = client
	fmt.Printf("Redis connected: %s\n", cfg.Addr)
}
