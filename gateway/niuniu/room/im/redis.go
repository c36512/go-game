package im

import (
	"fmt"

	"github.com/liangdas/mqantserver/gateway/common"
	"github.com/liangdas/mqantserver/internal/redis"
)

const (
	// imRedisName 是牛牛房间 IM 相关数据统一使用的 Redis 连接名。
	imRedisName = "MaintainNoticeRedis"
)

// getIMRedis 返回牛牛房间 IM 相关逻辑使用的 Redis 连接。
func getIMRedis() (*redis.RedisClient, error) {
	rdb := common.RedisMap[imRedisName]
	if rdb == nil || rdb.Client == nil {
		return nil, fmt.Errorf("%s redis not initialized", imRedisName)
	}
	return rdb, nil
}
