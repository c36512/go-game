package managers

import (
	"sync"

	"github.com/mlange-42/ark/ecs"
	"github.com/name5566/leaf/log"

	"server/texas_poker/components"
)

var TexasPokerRoomsManager = &struct_texas_room{}    // 德州扑克房间管理器

type struct_texas_room struct {    // 德州扑克房间结构体
	sync.RWMutex    // 读写锁，保护下面的 map 并发安全，比普通互斥锁性能更好
	map_ids_rooms map[string]ecs.Entity    // RoomId 与 ECS 房间实体的映射
	map_users_rooms map[string]string    // UserId 与 RoomId 的映射
	ecs_world *ecs.World    // ECS 世界的指针
	ecs_map_room_info ecs.Map[components.EcsComponentTexasPokerRoomInfo]    // ECS 的 Map 存取器
}

func (struct_room *struct_texas_room) InitTexasPokerRoom(ecs_world *ecs.World) {    // 初始化德州扑克房间管理器，绑定 ECS World
	struct_room.map_users_rooms = make(map[string]string)    // 初始化用户与房间的映射
	struct_room.map_ids_rooms = make(map[string]ecs.Entity)    // 初始化 RoomId 与 ECS 实体的映射
	struct_room.ecs_world = ecs_world    // 注入外部传入的 ECS 世界实例

	struct_room.ecs_map_room_info = *ecs.NewMap[components.EcsComponentTexasPokerRoomInfo](ecs_world)    // 初始化 ECS 组件访问器

	log.Debug("My: 德州扑克房间管理器，初始化已成功")
}

func (struct_room *struct_texas_room) CreateRoomEntity(room_id string) {    // 创建房间实体
	struct_room.Lock()
	defer struct_room.Unlock()

	struct_room.map_ids_rooms[room_id] = struct_room.ecs_world.NewEntity()    // ECS 中创建实体
}

func (struct_room *struct_texas_room) ReadRoomEntity(room_id string) (ecs.Entity, bool) {    // 读取房间实体
	struct_room.RLock()
	defer struct_room.RUnlock()

	entity, ok := struct_room.map_ids_rooms[room_id]

	return entity, ok
}

func (struct_room *struct_texas_room) DeleteRoomEntity(room_id string) {    // 删除房间实体，同时从 Ark World 中移除
	struct_room.Lock()
	defer struct_room.Unlock()
	
	if ecs_entity, ok := struct_room.map_ids_rooms[room_id]; ok {
		struct_room.ecs_world.RemoveEntity(ecs_entity) 
		delete(struct_room.map_ids_rooms, room_id)

		for my_user_id, my_room_id := range struct_room.map_users_rooms {    // 遍历清理绑定在该房间上的用户
			if my_room_id == room_id {
				delete(struct_room.map_users_rooms, my_user_id)
			}
		}
	}
}

func (struct_room *struct_texas_room) CreateRoomInfo(room_id string, 
	                                                 room_info *components.EcsComponentTexasPokerRoomInfo) ecs.Entity {

	entity_room, ok := struct_room.ReadRoomEntity(room_id)    // 读取房间实体
	
	if false == ok {
		log.Debug("My: 无法读取房间实体")

		return entity_room
	}
	
	struct_room.ecs_map_room_info.Add(entity_room, room_info)    // 房间实体添加房间信息组件

	return entity_room
}    // 创建房间信息

func (struct_room *struct_texas_room) ReadRoomInfo(room_id string) *components.EcsComponentTexasPokerRoomInfo {
	ecs_entity_room, ok := struct_room.ReadRoomEntity(room_id)

	if !ok {
		return nil
	}
	
	if !struct_room.ecs_world.Alive(ecs_entity_room) {    // 检查实体是否还存活
		return nil
	}

	if !struct_room.ecs_map_room_info.Has(ecs_entity_room) {    // 检查实体是否拥有该组件
		return nil
	}

	return struct_room.ecs_map_room_info.Get(ecs_entity_room)    // 直接获取指针，无需手动类型断言
}    // 读取房间信息

func (struct_room *struct_texas_room) UpdateRoomInfo(room_id string, room_status string) {    // 更新房间信息
	if room_info := struct_room.ReadRoomInfo(room_id); room_info != nil {
		room_info.RoomStatus = room_status    // 直接通过指针修改
	}
}

func (struct_room *struct_texas_room) BindUserToRoom(user_id string, room_id string) {    // 绑定用户到房间，玩家进入房间时调用
	struct_room.Lock()
	defer struct_room.Unlock()

	struct_room.map_users_rooms[user_id] = room_id

	log.Debug( "My: struct_room.map_users_rooms[%s] => %s", user_id, struct_room.map_users_rooms[user_id] )
}

func (struct_room *struct_texas_room) UnbindUser(user_id string) {    // 解绑用户，玩家离开房间时调用
	struct_room.Lock()
	defer struct_room.Unlock()

	delete(struct_room.map_users_rooms, user_id)
}

func (struct_room *struct_texas_room) GetRoomIdByUserId(user_id string) (string, bool) {    // 通过用户 ID 获取房间 ID
	struct_room.RLock()
	defer struct_room.RUnlock()

	room_id, ok := struct_room.map_users_rooms[user_id]

	return room_id, ok
}

func (struct_room *struct_texas_room) GetEntityByUserId(user_id string) (ecs.Entity, bool) {    // 通过用户 ID 直接获取房间实体
	struct_room.RLock()
	defer struct_room.RUnlock()

	room_id, ok := struct_room.map_users_rooms[user_id]

	if !ok {
		return ecs.Entity{}, false
	}

	return struct_room.ReadRoomEntity(room_id)
}