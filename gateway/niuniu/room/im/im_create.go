package im

import (
	"context"
	"time"

	commonim "github.com/liangdas/mqantserver/gateway/common/im"
)

// GetRoomTTL 将房间持续时间转换为 Redis 过期时间，避免映射长期残留。
func GetRoomTTL(roomLastMinute int32) time.Duration {
	if roomLastMinute <= 0 {
		roomLastMinute = 24 * 60
	}
	return time.Duration(roomLastMinute) * time.Minute
}

// CreateRoomMapping 创建 IM 语音房，并把牛牛房间与 IM 房间的关系写入 Redis。
func CreateRoomMapping(ctx context.Context, roomID string, creatorUID int64, ttl time.Duration) (*RoomMapping, error) {
	// tname 当前直接使用牛牛房间号，这样 join 时也能按同一名字取 token。
	cid, err := commonim.CreateRoom(ctx, creatorUID, roomID)
	if err != nil {
		return nil, err
	}

	// 语音房创建成功后，缓存业务房间与语音房的对应关系。
	mapping := &RoomMapping{
		RoomID:      roomID,
		ChannelName: roomID,
		IMRoomID:    cid,
		CreatorUID:  creatorUID,
		CreatedAt:   time.Now().Unix(),
	}
	if err := saveRoomMapping(ctx, mapping, ttl); err != nil {
		return nil, err
	}
	return mapping, nil
}
