package repository

import (
	"context"
	"crypto/tls" // 👈 JANGAN LUPA INI!
	"log"
	"os"

	"github.com/redis/go-redis/v9"
)

var RDB *redis.Client

func InitRedis() {
	addr := os.Getenv("REDIS_ADDR")
	password := os.Getenv("REDIS_PASSWORD")

	redisOptions := &redis.Options{
		Addr:     addr,
		Password: password,
		DB:       0,
	}

	if addr != "" && addr != "localhost:6379" {
		redisOptions.TLSConfig = &tls.Config{
			MinVersion: tls.VersionTLS12,
		}
	} else {
		if addr == "" {
			redisOptions.Addr = "localhost:6379"
		}
	}

	RDB = redis.NewClient(redisOptions)

	_, err := RDB.Ping(context.Background()).Result()
	if err != nil {
		log.Fatal("Gagal konek ke Redis: ", err)
	}

	log.Println("⚡ Redis Connected Successfully!")
}

func GetRedis() *redis.Client {
	return RDB
}
