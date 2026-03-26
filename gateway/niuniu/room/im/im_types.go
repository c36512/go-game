package im

const (
	// 牛牛房间到 IM 房间映射详情的 Redis key 前缀。
	niuniuIMRoomKeyPrefix = "game:niuniu:im:room"
	// IM 房 cid 到牛牛房间号的 Redis key 前缀。
	niuniuIMVoiceRoomKeyPrefix = "game:niuniu:im:voice"
)

// RoomMapping 描述牛牛房间与 IM 房之间的映射关系。
type RoomMapping struct {
	// 牛牛业务房间号。
	RoomID string `json:"room_id"`
	// 传给 NewPlatform 的 IM 房名，当前直接使用牛牛房间号。
	ChannelName string `json:"channel_name"`
	// NewPlatform 返回的 IM 房 cid。
	IMRoomID int64 `json:"im_room_id"`
	// LegacyRoomID 用于兼容旧 Redis 数据中的 voice_room_id 字段。
	LegacyRoomID int64 `json:"voice_room_id,omitempty"`
	// 创建语音房时使用的创建者 uid。
	CreatorUID int64 `json:"creator_uid"`
	// 映射创建时间，便于排查问题。
	CreatedAt int64 `json:"created_at"`
}

// JoinIMInfo 是玩家进入房间时返回给上层的 IM 信息。
type JoinIMInfo struct {
	// IMRoomID 是返回给客户端的 IM 房标识，当前等于牛牛房间号。
	IMRoomID string
	// IMToken 是客户端进入 IM 房时使用的 token。
	IMToken string
	// IMAppKey 是客户端初始化 IM SDK 时使用的 appKey。
	IMAppKey string
}
