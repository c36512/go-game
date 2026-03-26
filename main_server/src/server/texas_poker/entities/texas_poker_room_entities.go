package entities

import (
	"sync"

	"github.com/mlange-42/ark/ecs"    // 实体组件系统 ECS 库
)

var (
	EcsEntityTexasPokerRoom ecs.Entity    // ECS 房间的实体

	entity_texas_poker_room ecs.Entity    // ECS 房间的实体，私有化变量，防止外部直接修改
	rw_mutex sync.RWMutex
)

func SetTexasPokerRoomEntity(entity ecs.Entity) {    // 安全设置房间实体
	rw_mutex.Lock()
	defer rw_mutex.Unlock()

	entity_texas_poker_room = entity
}

func GetTexasPokerRoomEntity() ecs.Entity {    // 安全获取房间实体
	rw_mutex.RLock()
	defer rw_mutex.RUnlock()

	return entity_texas_poker_room
}