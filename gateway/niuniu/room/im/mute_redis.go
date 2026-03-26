package im

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/liangdas/mqantserver/internal/logger"
)

const (
	// voiceMuteRedisKeyPrefix 是单个玩家静音列表的 Redis key 前缀。
	voiceMuteRedisKeyPrefix = "Chat_VoiceMute"
	// voiceMuteRedisIndexKeyPrefix 是房间内已写入静音列表玩家索引的 Redis key 前缀。
	voiceMuteRedisIndexKeyPrefix = "Chat_VoiceMute_Index"
)

// getVoiceMuteRedisKey 生成某个房间下单个玩家的静音列表 key。
func getVoiceMuteRedisKey(roomID string, uid int64) string {
	return fmt.Sprintf("%s_%s_%d", voiceMuteRedisKeyPrefix, roomID, uid)
}

// getVoiceMuteRedisIndexKey 生成某个房间的静音列表索引 key。
func getVoiceMuteRedisIndexKey(roomID string) string {
	return fmt.Sprintf("%s_%s", voiceMuteRedisIndexKeyPrefix, roomID)
}

// getVoiceMuteTTL 计算静音列表在 Redis 中的过期时间。
func getVoiceMuteTTL(roomLast int32, createTime time.Time) time.Duration {
	if roomLast <= 0 {
		return time.Minute
	}

	ttl := time.Until(createTime.Add(time.Duration(roomLast) * time.Minute))
	if ttl <= 0 {
		return time.Second
	}

	return ttl
}

// LoadMuteFromRedis 从 Redis 读取某个玩家的静音列表，并同步回内存缓存。
func LoadMuteFromRedis(roomID string, voiceMute map[int64]map[int64]struct{}, uid int64) ([]int64, error) {
	rdb, err := getIMRedis()
	if err != nil {
		return nil, err
	}

	members, err := rdb.SMembers(context.Background(), getVoiceMuteRedisKey(roomID, uid))
	if err != nil {
		return nil, err
	}

	targetUIDs := make([]int64, 0, len(members))
	for _, member := range members {
		targetUID, err := strconv.ParseInt(member, 10, 64)
		if err != nil {
			logger.Warnf("invalid voice mute uid in redis, roomId=%v, uid=%v, target=%v, err=%v", roomID, uid, member, err)
			continue
		}

		targetUIDs = append(targetUIDs, targetUID)
	}

	return ReplaceMute(voiceMute, uid, targetUIDs), nil
}

// SaveMuteToRedis 将某个玩家当前的静音列表写回 Redis。
func SaveMuteToRedis(roomID string, roomLast int32, createTime time.Time, voiceMute map[int64]map[int64]struct{}, uid int64) error {
	rdb, err := getIMRedis()
	if err != nil {
		return err
	}

	ctx := context.Background()
	voiceKey := getVoiceMuteRedisKey(roomID, uid)
	indexKey := getVoiceMuteRedisIndexKey(roomID)
	ttl := getVoiceMuteTTL(roomLast, createTime)
	targetUIDs := PackMuteUIDs(voiceMute, uid)
	pipe := rdb.Client.TxPipeline()

	if len(targetUIDs) == 0 {
		pipe.Del(ctx, voiceKey)
		pipe.SRem(ctx, indexKey, uid)
	} else {
		members := make([]interface{}, 0, len(targetUIDs))
		for _, targetUID := range targetUIDs {
			members = append(members, targetUID)
		}

		pipe.Del(ctx, voiceKey)
		pipe.SAdd(ctx, voiceKey, members...)
		pipe.Expire(ctx, voiceKey, ttl)
		pipe.SAdd(ctx, indexKey, uid)
		pipe.Expire(ctx, indexKey, ttl)
	}

	if _, err := pipe.Exec(ctx); err != nil {
		return err
	}

	if len(targetUIDs) != 0 {
		return nil
	}

	count, err := rdb.SCard(ctx, indexKey)
	if err != nil {
		return err
	}
	if count == 0 {
		return rdb.Del(ctx, indexKey)
	}

	return rdb.SetExpire(ctx, indexKey, ttl)
}

// ClearMuteFromRedis 清理房间内所有玩家的静音列表。
func ClearMuteFromRedis(roomID string) {
	rdb, err := getIMRedis()
	if err != nil {
		return
	}

	ctx := context.Background()
	indexKey := getVoiceMuteRedisIndexKey(roomID)
	members, err := rdb.SMembers(ctx, indexKey)
	if err != nil {
		logger.Errorf("clearVoiceMuteFromRedis failed, roomId=%v, err=%v", roomID, err)
		return
	}

	keys := make([]string, 0, len(members)+1)
	keys = append(keys, indexKey)
	for _, member := range members {
		keys = append(keys, fmt.Sprintf("%s_%s_%s", voiceMuteRedisKeyPrefix, roomID, member))
	}

	if err := rdb.Del(ctx, keys...); err != nil {
		logger.Errorf("clearVoiceMuteFromRedis del failed, roomId=%v, err=%v", roomID, err)
	}
}
