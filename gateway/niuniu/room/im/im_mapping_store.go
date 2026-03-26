package im

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// getNiuNiuIMRoomKey 生成“牛牛房间 -> IM 映射详情”的 Redis key。
func getNiuNiuIMRoomKey(roomID string) string {
	return fmt.Sprintf("%s:%s", niuniuIMRoomKeyPrefix, roomID)
}

// getNiuNiuIMVoiceRoomKey 生成“语音房 cid -> 牛牛房间号”的 Redis key。
func getNiuNiuIMVoiceRoomKey(voiceRoomID int64) string {
	return fmt.Sprintf("%s:%d", niuniuIMVoiceRoomKeyPrefix, voiceRoomID)
}

// saveRoomMapping 将牛牛房间和 IM 语音房的映射同时写入 Redis。
func saveRoomMapping(ctx context.Context, mapping *RoomMapping, ttl time.Duration) error {
	if mapping == nil {
		return errors.New("im room mapping is nil")
	}
	rdb, err := getIMRedis()
	if err != nil {
		return err
	}
	if ttl <= 0 {
		ttl = time.Minute
	}

	data, err := json.Marshal(mapping)
	if err != nil {
		return err
	}
	mapping.LegacyRoomID = mapping.IMRoomID

	// 两个 key 一起落库，保证正反向查询都能用。
	pipe := rdb.Client.TxPipeline()
	pipe.Set(ctx, getNiuNiuIMRoomKey(mapping.RoomID), data, ttl)
	pipe.Set(ctx, getNiuNiuIMVoiceRoomKey(mapping.IMRoomID), mapping.RoomID, ttl)
	_, err = pipe.Exec(ctx)
	return err
}

// loadRoomMapping 按牛牛房间号读取 IM 映射详情。
func loadRoomMapping(ctx context.Context, roomID string) (*RoomMapping, error) {
	rdb, err := getIMRedis()
	if err != nil {
		return nil, err
	}

	val, err := rdb.Client.Get(ctx, getNiuNiuIMRoomKey(roomID)).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil
		}
		return nil, err
	}

	mapping := &RoomMapping{}
	if err := json.Unmarshal([]byte(val), mapping); err != nil {
		return nil, err
	}
	if mapping.IMRoomID == 0 && mapping.LegacyRoomID > 0 {
		mapping.IMRoomID = mapping.LegacyRoomID
	}
	return mapping, nil
}

// ClearRoomMapping 清理牛牛房间对应的 IM 映射，房间销毁或回滚时会用到。
func ClearRoomMapping(ctx context.Context, roomID string) error {
	rdb, err := getIMRedis()
	if err != nil {
		return err
	}

	mapping, err := loadRoomMapping(ctx, roomID)
	if err != nil {
		return err
	}
	if mapping == nil {
		return nil
	}

	pipe := rdb.Client.TxPipeline()
	pipe.Del(ctx, getNiuNiuIMRoomKey(roomID))
	if mapping.IMRoomID > 0 {
		pipe.Del(ctx, getNiuNiuIMVoiceRoomKey(mapping.IMRoomID))
	}
	_, err = pipe.Exec(ctx)
	return err
}
