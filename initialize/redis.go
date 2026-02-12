package initialize

import (
	"context"
	"fmt"
	"go-gacha-service/global"

	"github.com/redis/go-redis/v9"
)

func InitRedis() {
	rdb := redis.NewClient(&redis.Options{
		Addr:     global.ServerConfigObj.Redis.Addr,
		Password: global.ServerConfigObj.Redis.Password,
		DB:       global.ServerConfigObj.Redis.DB,
	})

	_, err := rdb.Ping(context.Background()).Result()
	if err != nil {
		panic(fmt.Errorf("redis connect fail: %s", err))
	}

	global.Redis = rdb
	fmt.Println("redis connect success")
}
