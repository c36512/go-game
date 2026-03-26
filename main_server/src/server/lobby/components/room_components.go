package components

type EcsComponentRoomId struct {    // ECS 房间的 ID 组件
	RoomId string
}

type EcsComponentRoomName struct {    // ECS 房间名组件
	RoomName string
}

type EcsComponentRoomInfo struct {    // ECS 房间信息组件
	RoomId string
	RoomName string
	RoomType string
	RoomCreator string
	RoomStatus string
	RoomPlayers string
	RoomPokers string
	RoomCount int32
	MaxPlayers int32
	NowPlayers int32
	GameType string
}