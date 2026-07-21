package config

import (
	"log"
	"time"

	"lab3/pkg/middlewares"
	redisClient "lab3/pkg/redis"

	"github.com/spf13/viper"
)

type Config struct {
	App struct {
		Name string
		Port string
	}
	Database struct {
		Dsn          string
		MaxIdleConns int
		MaxOpenConns int
	}
	Jwt struct {
		Secret  string
		ExpireH int // Token 过期小时数，默认 24
	}
	Redis struct {
		Addr     string
		Password string
		DB       int
	}
}

var AppConfig *Config

func InitConfig() {
	viper.SetConfigFile("internal/config/config.yaml")
	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("Error reading config file, %s", err)
	}

	AppConfig = &Config{}
	err := viper.Unmarshal(AppConfig)
	if err != nil {
		log.Fatalf("Error unmarshaling config: %v", err)
	}

	InitDB()
	redisClient.InitRedis(redisClient.Config{
		Addr:     AppConfig.Redis.Addr,
		Password: AppConfig.Redis.Password,
		DB:       AppConfig.Redis.DB,
	})
	// 初始化 JWT 中间件密钥
	middlewares.InitJwt(AppConfig.Jwt.Secret)
	if AppConfig.Jwt.ExpireH > 0 {
		middlewares.TokenExpiry = time.Duration(AppConfig.Jwt.ExpireH) * time.Hour
	}
}
