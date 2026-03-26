package im

import (
	"context"

	commonim "github.com/liangdas/mqantserver/gateway/common/im"
)

// SetupRoom 对外暴露“创建牛牛房对应语音房”的高层入口。
func SetupRoom(ctx context.Context, roomID string, creatorUID int64, roomLastMinute int32) error {
	_, err := CreateRoomMapping(ctx, roomID, creatorUID, GetRoomTTL(roomLastMinute))
	return err
}

// CleanupRoom 对外暴露“清理牛牛房对应语音房映射”的高层入口。
func CleanupRoom(ctx context.Context, roomID string) error {
	return ClearRoomMapping(ctx, roomID)
}

// BuildJoinIMInfo 对外暴露“玩家进房时获取 IM 入房信息”的高层入口。
func BuildJoinIMInfo(ctx context.Context, roomID string, uid int64) (*JoinIMInfo, error) {
	info := &JoinIMInfo{
		IMRoomID: roomID,
	}

	appKey, err := commonim.GetAppKey(ctx)
	if err != nil {
		return info, err
	}
	info.IMAppKey = appKey

	token, _, err := GetRoomToken(ctx, roomID, uid)
	if err != nil {
		return info, err
	}

	info.IMToken = token
	return info, nil
}
