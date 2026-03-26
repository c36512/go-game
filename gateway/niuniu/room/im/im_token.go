package im

import (
	"context"
	"fmt"

	commonim "github.com/liangdas/mqantserver/gateway/common/im"
)

// GetRoomToken 玩家进入牛牛房间时，按房间号换取语音 token 返回给前端。
func GetRoomToken(ctx context.Context, roomID string, uid int64) (string, *RoomMapping, error) {
	mapping, err := loadRoomMapping(ctx, roomID)
	if err != nil {
		return "", nil, err
	}
	if mapping == nil {
		return "", nil, fmt.Errorf("im room mapping not found, room_id=%s", roomID)
	}

	// token 接口仍然按 channelName 取，所以这里使用缓存里的 ChannelName。
	token, err := commonim.GetRoomToken(ctx, uid, mapping.ChannelName)
	if err != nil {
		return "", mapping, err
	}
	return token, mapping, nil
}
