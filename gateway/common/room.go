package common

import (
	"context"
	"strconv"

	"github.com/liangdas/mqantserver/internal/logger"
	"github.com/liangdas/mqantserver/protocol/pb"
)

var RoomPublisher *EventPublisher

func LoadRoomFromRedis(ctx context.Context, roomID string) *pb.RoomInfo {
	rdb := RedisMap["lobby"].Client
	roomKey := GetNiuNiuRoomKey(roomID)
	data, err := rdb.HGetAll(ctx, roomKey).Result()
	if err != nil {
		logger.Errorf("loadRoomFromRedis failed, roomKey=%v", roomKey)
		return nil
	}

	roomInfo := &pb.RoomInfo{
		RoomId: roomID,
		Name:   data["name"],
	}

	val, _ := strconv.Atoi(data["maxSit"])
	roomInfo.MaxSit = int32(val)
	val, _ = strconv.Atoi(data["useSit"])
	roomInfo.UseSit = int32(val)
	val, _ = strconv.Atoi(data["closeTime"])
	roomInfo.CloseTime = int64(val)
	val, _ = strconv.Atoi(data["lowBet"])
	roomInfo.LowBet = int32(val)
	val, _ = strconv.Atoi(data["bankerMode"])
	roomInfo.BankerMode = int32(val)
	val, _ = strconv.Atoi(data["maxTurnRound"])
	roomInfo.MaxTurnRound = int32(val)
	roomInfo.Name = data["name"]
	roomInfo.HasPassword = len(data["password"]) != 0
	val, _ = strconv.Atoi(data["minPlayer"])
	roomInfo.MinPlayer = int32(val)
	val, _ = strconv.Atoi(data["enterGold"])
	roomInfo.EnterGold = int32(val)
	return roomInfo
}

func LoadRoomsFromRedis(clubId int32) (rooms map[string]*pb.RoomInfo, err error) {
	roomsKey := GetNiuNiuClubKey(clubId)
	ctx := context.Background()
	rdb := RedisMap["lobby"].Client
	ids, err := rdb.ZRange(ctx, roomsKey, 0, -1).Result()
	if err != nil {
		logger.Errorf("ZRevRange failed, err=%v", roomsKey)
		return nil, err
	}

	rooms = make(map[string]*pb.RoomInfo)
	for _, roomID := range ids {
		roomInfo := LoadRoomFromRedis(ctx, roomID)
		if roomInfo == nil {
			continue
		}
		rooms[roomID] = roomInfo
	}

	return
}
