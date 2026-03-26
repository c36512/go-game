package utilities

import (
	"context"
	"sync"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/name5566/leaf/log"

	"server/conf"
)

var (
	client_redis *redis.Client
	once_redis sync.Once
)

func SingletonRedis() *redis.Client{    // Redis 全局客户端单例
	once_redis.Do(func() {
		client_redis = redis.NewClient(&redis.Options{
			Addr: conf.Server.Redis.Address,    // Redis 地址
			Password: conf.Server.Redis.Password,    // Redis 密码
			DB: conf.Server.Redis.Database,    // Redis database

			PoolSize: 160,    // 连接池配置，最大连接数（默认 10 * CPU 核心数）
			MinIdleConns: 20,    // 最小空闲连接数
			MaxRetries: 3,    // 命令执行失败重试次数
			IdleTimeout: 5 * time.Minute,    // 空闲连接回收时间
			DialTimeout: 5 * time.Second,    // 连接建立超时
		})

        context_with_timeout, cancel := context.WithTimeout(context.Background(), 5 * time.Second)    // 初始化检查的临时 Context
        defer cancel()

		if _, error_redis := client_redis.Ping(context_with_timeout).Result(); error_redis != nil {    // 初始化的时候， Ping
			log.Debug( "My: SingletonRedis 连接 Redis 有错误，error_redis.Error() => " + error_redis.Error() )

			return
		}

		log.Debug("My: SingletonRedis 已成功连接 Redis")
	})

	return client_redis
}