package redis

import (
	"github.com/redis/go-redis/v9"
)

func NewRedisCLient(Addr, Password string, DB int) *redis.Client {
	rdb := redis.NewClient(&redis.Options{
		Addr:     Addr,
		DB:       DB,
		Password: Password,
	})

	return rdb
}
