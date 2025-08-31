package config

import (
	"fmt"
	"os"
)

type Config struct {
	HTTPPort string
	GrpcPort string
	Addr     string
	DSN      string
	RedisURL string
}

func NewConfig() *Config {
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPassword, dbName)

	redisHost := os.Getenv("REDIS_HOST")
	redisPort := os.Getenv("REDIS_PORT")
	redisAddr := fmt.Sprintf("%s:%s", redisHost, redisPort)

	HTTPPort := os.Getenv("HTTP_PORT")
	GRPCPort := os.Getenv("GRPC_PORT")

	return &Config{
		HTTPPort: HTTPPort,
		GrpcPort: GRPCPort,
		RedisURL: redisAddr,
		DSN:      dsn,
		Addr:     "localhost",
	}
}
