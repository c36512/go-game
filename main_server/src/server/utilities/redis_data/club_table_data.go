package redis_data

import (
	"context"
	"fmt"
	"server/utilities"
	"strconv"
	"time"

	"github.com/name5566/leaf/log"
)

// GetAllClubTableInfo 获取俱乐部的所有牌桌快照
// 对应 cservice: PublicRedis.GetAllClubTableInfo
func GetAllClubTableInfo(clubId int) map[string]string {
	redisClient := utilities.SingletonRedis()
	if redisClient == nil {
		log.Error("My: GetAllClubTableInfo 失败，Redis 连接为空")
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	key := fmt.Sprintf("ClubTableInfo_%d", clubId)
	rows, err := redisClient.HGetAll(ctx, key).Result()
	if err != nil {
		log.Error("My: GetAllClubTableInfo Redis HGetAll 失败 key=%s err=%v", key, err)
		return nil
	}

	return rows
}

// GetServerState 获取服务器状态
// 0:未启用 1:正常 2:维护 3:测试 4:进程没开(默认 1)
// 对应 cservice: RedisCahche.GetServerState
func GetServerState(serverId int) int {
	redisClient := utilities.SingletonRedis()
	if redisClient == nil {
		return 1
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	stateStr, err := redisClient.HGet(ctx, "nServerId_State", strconv.Itoa(serverId)).Result()
	if err != nil || stateStr == "" {
		return 1
	}

	state, parseErr := strconv.Atoi(stateStr)
	if parseErr != nil {
		return 1
	}
	return state
}
