package im

import "time"

// LoadPlayerMuteList 对外暴露“加载玩家静音列表”的高层入口。
// 即使 Redis 读取失败，也会把当前内存里的静音列表返回给上层兜底。
func LoadPlayerMuteList(roomID string, voiceMute map[int64]map[int64]struct{}, uid int64) ([]int64, error) {
	muteUIDs, err := LoadMuteFromRedis(roomID, voiceMute, uid)
	if err != nil {
		return PackMuteUIDs(voiceMute, uid), err
	}
	return muteUIDs, nil
}

// HasPlayerMute 对外暴露“判断是否已经静音”的高层入口。
func HasPlayerMute(voiceMute map[int64]map[int64]struct{}, uid, targetUID int64) bool {
	return HasMute(voiceMute, uid, targetUID)
}

// UpdatePlayerMute 对外暴露“更新玩家静音状态并写回 Redis”的高层入口。
// 写回失败时会自动回滚内存中的修改，避免内存态和 Redis 不一致。
func UpdatePlayerMute(roomID string, roomLast int32, createTime time.Time, voiceMute map[int64]map[int64]struct{}, uid, targetUID int64, muted bool) ([]int64, error) {
	oldMuteUIDs := PackMuteUIDs(voiceMute, uid)
	newMuteUIDs := SetMute(voiceMute, uid, targetUID, muted)
	if err := SaveMuteToRedis(roomID, roomLast, createTime, voiceMute, uid); err != nil {
		ReplaceMute(voiceMute, uid, oldMuteUIDs)
		return oldMuteUIDs, err
	}
	return newMuteUIDs, nil
}

// ClearRoomMute 对外暴露“清理整个房间静音数据”的高层入口。
func ClearRoomMute(roomID string) {
	ClearMuteFromRedis(roomID)
}
