package redis

import (
	"context"
	"errors"
	"fmt"
	"github.com/redis/go-redis/v9"
	"time"
)

var rdb *redis.Client
var ctx context.Context

func init() {
	rdb = redis.NewClient(&redis.Options{
		Addr:     "192.168.15.10:13679",
		Password: "iodRedis",
		DB:       3, // DB 3
	})
	ctx = context.Background()
	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		fmt.Println("连接失败:", err)
		return
	}
}
func LoadUserName(host string, username string) (err error) {
	err = rdb.Set(ctx, host, username, 600*time.Second).Err()
	return err
}

func UnloadUserName(host string) (err error) {
	err = rdb.Del(ctx, host).Err()
	return err
}

func GetUserName(host string) (result string, err error) {
	result, err = rdb.Get(ctx, host).Result()
	if errors.Is(err, redis.Nil) {
		err = fmt.Errorf("用户态失效: %v", err)
	}
	return result, err
}

func GetLoginUserNumbers() (count int64) {
	count, _ = rdb.PFCount(ctx, "users").Result()
	fmt.Println(count)
	return count
}

func AddLoginUserNumbers(user string) (err error) {
	err = rdb.PFAdd(ctx, "users", user).Err()
	if GetLoginUserNumbers() == 1 {
		rdb.Expire(ctx, "users", 24*time.Hour)
	}
	return err
}
