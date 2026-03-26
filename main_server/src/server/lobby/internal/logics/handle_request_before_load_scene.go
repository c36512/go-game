package logics

import (
	"context"
	"strconv"

	"server/msg"
	"server/utilities"

	"github.com/name5566/leaf/gate"
	"github.com/name5566/leaf/log"

	"google.golang.org/protobuf/proto"
)

// 响应结果常量
const (
	RESULT_SUCCESS          = 0   // 成功(可以加载场景)
	RESULT_GOLD_NOT_ENOUGH  = 101 // 金币不足
	RESULT_IN_OTHER_GAME    = 200 // 在其他游戏玩(或同游戏不同房间)
	RESULT_GAME_ENDED       = 201 // 游戏已经结束
	RESULT_ROOM_CLOSED      = 300 // 房间已关闭
	RESULT_GAME_MAINTAINING = 301 // 游戏维护中
)

// UserPlayingGame 用户当前游戏状态
type UserPlayingGame struct {
	GameId        int
	RoomId        int
	GameServerKey string
	GameName      string
	TableId       string
	IsSeat        int
}

// GetUserPlayingGame 从 Redis 获取用户当前游戏状态
// TODO: 迁移到redis目录
func GetUserPlayingGame(userId int) *UserPlayingGame {
	client := utilities.SingletonRedis()
	if client == nil {
		return nil
	}

	ctx := context.Background()
	key := "PublicUserInfo_" + strconv.Itoa(userId)

	// 使用 HMGet 一次获取多个字段
	result, err := client.HMGet(ctx, key, "nGameId", "nRoomId", "sGameServerKey", "sGameName", "sTableId", "nIsSeat").Result()
	if err != nil {
		log.Debug("My: GetUserPlayingGame Redis 错误: %v", err)
		return nil
	}

	playing := &UserPlayingGame{
		GameId: -1,
		RoomId: -1,
	}

	if result[0] != nil {
		if gameIdStr, ok := result[0].(string); ok {
			playing.GameId, _ = strconv.Atoi(gameIdStr)
		}
	}
	if result[1] != nil {
		if roomIdStr, ok := result[1].(string); ok {
			playing.RoomId, _ = strconv.Atoi(roomIdStr)
		}
	}
	if result[2] != nil {
		if serverKey, ok := result[2].(string); ok {
			playing.GameServerKey = serverKey
		}
	}
	if result[3] != nil {
		if gameName, ok := result[3].(string); ok {
			playing.GameName = gameName
		}
	}
	if result[4] != nil {
		if tableId, ok := result[4].(string); ok {
			playing.TableId = tableId
		}
	}
	if result[5] != nil {
		if isSeatStr, ok := result[5].(string); ok {
			playing.IsSeat, _ = strconv.Atoi(isSeatStr)
		}
	}

	return playing
}

func HandleRequestBeforeLoadScene(args []interface{}) {
	message := args[0].(*msg.BeforeLoadScenceReq)
	agent := args[1].(gate.Agent)

	log.Debug("My: handle_request_before_load_scene 收到 message => %v", message)

	// 获取用户 Session
	userSession := agent.UserData().(*UserSession)
	if userSession == nil {
		log.Debug("My: BeforeLoadScene 用户未登录")
		agent.WriteMsg(&msg.BeforeLoadScenceRsp{
			NResult: proto.Int32(RESULT_GAME_ENDED),
			SErrStr: proto.String("用户未登录"),
		})
		return
	}

	// 获取请求参数
	gameId := int(message.GetNGameId())
	roomId := int(message.GetNRoomId())
	if roomId == 0 {
		roomId = -1
	}

	// TODO: 从 ECS 或 Session 获取 userId
	userId := 0 // 需要从 userSession 中获取实际的 userId

	// 获取用户当前游戏状态
	// TODO : 通过德州的游戏实体获取当前的游戏状态
	currentPlaying := GetUserPlayingGame(userId)
	currentGameId := -1
	currentRoomId := -1
	tableId := ""

	if currentPlaying != nil {
		currentGameId = currentPlaying.GameId
		currentRoomId = currentPlaying.RoomId
		tableId = currentPlaying.TableId
	}

	log.Debug("My: BeforeLoadScene userId=%d, gameId=%d, roomId=%d, currentGameId=%d, currentRoomId=%d",
		userId, gameId, roomId, currentGameId, currentRoomId)

	// 初始化响应
	rsp := &msg.BeforeLoadScenceRsp{
		NResult: proto.Int32(RESULT_SUCCESS),
	}

	// 检查 roomId == -1 的情况

	if roomId == -1 {
		if gameId != currentGameId {
			rsp.NResult = proto.Int32(RESULT_GAME_ENDED)
			rsp.SErrStr = proto.String("nRoomId Error or Game already end")
			log.Debug("My: BeforeLoadScene %s", *rsp.SErrStr)
		}

		agent.WriteMsg(rsp)
		return
	}

	// 检查是否在其他游戏中
	if currentGameId > 0 {
		// 游戏不同 或 有桌子ID 或 房间不同
		if currentGameId != gameId ||
			(tableId != "" && len(tableId) > 2) ||
			(currentRoomId > 0 && roomId != currentRoomId) {
			rsp.NResult = proto.Int32(RESULT_IN_OTHER_GAME)
			rsp.NGameId = proto.Int32(int32(currentGameId))
			rsp.NRoomId = proto.Int32(int32(currentRoomId))
			rsp.STableId = proto.String(tableId)
			rsp.SErrStr = proto.String("In other game playing or other room")
			log.Debug("My: BeforeLoadScene %s", *rsp.SErrStr)
		}
		agent.WriteMsg(rsp)
		return
	}

	// TODO: 获取用户信息（金币、ShopID 等）
	// TODO: 获取房间配置
	// TODO: 检查游戏是否维护中
	// TODO: 检查白名单
	// TODO: 检查金币是否足够

	// 暂时直接返回成功
	agent.WriteMsg(rsp)
	log.Debug("My: handle_request_before_load_scene 已响应 nResult=%d", *rsp.NResult)
}
