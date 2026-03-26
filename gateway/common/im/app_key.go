package im

import (
	"context"
	"errors"
	"fmt"

	"github.com/liangdas/mqantserver/gateway/common"
	"github.com/redis/go-redis/v9"
)

const (
	// appConfigRedisName 是 IM 配置所在的 Redis 连接名。
	appConfigRedisName = "MaintainNoticeRedis"
	// appConfigRedisKey 是 IM 配置所在的 Redis hash key。
	appConfigRedisKey = "IMAppWebKey"
	// appKeyFieldName 是 Cservice 与 NewPlatform 共同使用的 appKey 字段名。
	appKeyFieldName = "appKey"
)

// GetAppKey 从 MaintainNoticeRedis 读取 IM appKey，读取来源与 NewPlatform 的 IM 配置保持一致。
func GetAppKey(ctx context.Context) (string, error) {
	rdb := common.RedisMap[appConfigRedisName]
	if rdb == nil || rdb.Client == nil {
		return "", fmt.Errorf("%s redis not initialized", appConfigRedisName)
	}
	if ctx == nil {
		ctx = context.Background()
	}

	appKey, err := rdb.Client.HGet(ctx, appConfigRedisKey, appKeyFieldName).Result()
	if errors.Is(err, redis.Nil) {
		return "", nil
	}
	return appKey, err
}
