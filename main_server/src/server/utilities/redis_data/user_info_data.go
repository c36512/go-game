package redis_data

import (
	"context"
	"server/utilities"
	"strconv"
	"time"

	"github.com/name5566/leaf/log"
)

var	PUBLIC_USER_INFO_KEY = "PublicUserInfo_"

// 获取用户组ID
func GetUserGroupId(userId string) string {
	client := utilities.SingletonRedis()

	key := PUBLIC_USER_INFO_KEY + userId
	subKey := "nGroupId"

	// 从本地缓存获取
	if cacheVal := GetChacheHash(key, subKey); cacheVal != nil {
		if s, ok := cacheVal.(string); ok {
			log.Debug("GetUserGroupId 命中本地缓存: %s", s)
			return s
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// 查询 Redis
	val, err := client.HGet(ctx, key, subKey).Result()
	if err != nil {
		log.Debug("My: GetUserGroupId Redis UserGroupId_ ->%s ERROR: %v", userId, err)
		return "-1"
	}

	if val == "" {
		return "-1"
	}

	// 保存到本地缓存
	SetChacheHash(key, subKey, val)

	return val
}

// GetUserLastEnterClub 获取玩家上一次登录的俱乐部
func GetUserLastEnterClub(userId string) int {
	client := utilities.SingletonRedis()

	key := PUBLIC_USER_INFO_KEY + userId
	subKey := "nLastClubId"

	// 从本地缓存获取
	if cacheVal := GetChacheHash(key, subKey); cacheVal != nil {
		if s, ok := cacheVal.(string); ok {
			if v, err := strconv.Atoi(s); err == nil {
				return v
			}
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// 查询 Redis
	val, err := client.HGet(ctx, key, subKey).Result()
	if err != nil {
		log.Debug("My: GetUserLastEnterClub Redis Error: %v", err)
		return -1
	}

	// 保存到本地缓存
	SetChacheHash(key, subKey, val)

	// 转换为 int
	lastClubId, err := strconv.Atoi(val)
	if err != nil {
		return -1
	}

	return lastClubId
}