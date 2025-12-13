package repository

import (
	"context"
	"log"

	"github.com/redis/go-redis/v9"
)

var RDB *redis.Client

func InitRedis() {
	RDB = redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
	})

	_, err := RDB.Ping(context.Background()).Result()
	if err != nil {
		log.Fatal("Gagal konek ke Redis: ", err)
	}

	log.Println("⚡ Redis Connected (Siap Ngebut)!")
}

func GetRedis() *redis.Client {
	return RDB
}
