package components

import (
	"sync"

	"github.com/alexclewontin/riverboat"
)

type EcsComponentTexasPokerRoomId struct {    // ECS 房间的 ID 组件
	RoomId string
}

type EcsComponentTexasPokerRoomName struct {    // ECS 房间名组件
	RoomName string
}

type EcsComponentTexasPokerRoomInfo struct {    // ECS 房间信息组件
	RoomId string
	RoomName string
	RoomType string
	RoomCreator string
	RoomStatus string
	RoomCount int32
	MaxPlayers int32
	GameType string
	LastActionTime int64    // 上次操作的 Unix 时间戳（秒）
    TimeoutSeconds int64    // 动作超时的时长

	MutexRoomInfo sync.Mutex    // 锁字段，保护 TexasPokerGame 的状态转换和 MapUsersPlayers 的并发读写
	TexasPokerGame *riverboat.Game    // 房间信息组件的德州游戏实例
	MapUsersPlayers map[string]uint    // UserId 与 Player 索引的映射	
}