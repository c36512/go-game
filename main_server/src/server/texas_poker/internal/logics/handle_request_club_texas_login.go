package logics

import (
	"github.com/name5566/leaf/gate"
	"github.com/name5566/leaf/log"
	"google.golang.org/protobuf/proto"

	"server/msg"
	"server/texas_poker/components"
	"server/texas_poker/managers"
)

func HandleRequestClubTexasLogin(args []interface{}) {
	message := args[0].(*msg.ClubDeZhouLogOnReq)    // 收到的消息
	agent := args[1].(gate.Agent)    // 消息的发送者

	log.Debug("My: HandleRequestClubTexasLogin 收到 message => %v", message)    // 输出收到的消息内容

	user_id_0 := "user_1"    // 假设用户 0 已登录，user_id 为 user_1
	user_id_1 := "user_2"
	room_id := "room_1"    // 假设用户已进入房间，room_id 为 room_1

	managers.TexasPokerRoomsManager.BindUserToRoom(user_id_0, room_id)    // 建立 UserId 到 RoomId 的映射
	managers.TexasPokerRoomsManager.BindUserToRoom(user_id_1, room_id)

	managers.TexasPokerRoomsManager.CreateRoomEntity(room_id)    // 创建房间实体

	var room_info components.EcsComponentTexasPokerRoomInfo    // 房间信息组件
	room_info.GameType = "TexasPoker"	
	room_info.RoomStatus = "open"														  

	managers.TexasPokerRoomsManager.CreateRoomInfo(room_id, &room_info)    // 创建房间信息，房间实体添加房间信息组件

	ecs_entity_room, ok := managers.TexasPokerRoomsManager.ReadRoomEntity(room_id)    // 读取房间实体

	if false == ok {
		log.Debug("My: 无法读取房间实体")

		return
	}

	managers.TexasPokerPlayManager.SetTexasPokerGame(&ecs_entity_room)    // 设置房间实体的德州游戏实例

	player_0 := managers.TexasPokerPlayManager.DoAddPlayer(user_id_0)    // 添加玩家到游戏，下标 0
	player_1 := managers.TexasPokerPlayManager.DoAddPlayer(user_id_1)

	error_riverboat := managers.TexasPokerPlayManager.DoBuyIn(player_0, 1000)    // 玩家买入筹码
	error_riverboat = managers.TexasPokerPlayManager.DoBuyIn(player_1, 1000)

	error_riverboat = managers.TexasPokerPlayManager.DoToggleReady(player_0, 0)    // 玩家准备就绪
	error_riverboat = managers.TexasPokerPlayManager.DoToggleReady(player_1, 0)

	// player_0 是庄家，引擎根据 Config 扣除小盲 10，大盲 25 ，发底牌，PreFlop 翻牌前
	error_riverboat = managers.TexasPokerPlayManager.DoDeal(player_0, 0)

	error_riverboat = managers.TexasPokerPlayManager.DoBet(player_0, 15)    // player_0 是庄家，也是小盲(下 10)，需要 Call (跟注 15)
	error_riverboat = managers.TexasPokerPlayManager.DoBet(player_1, 0)    // player_1 是大盲(下 25)，Check (下 0) ，下注平衡，引擎自动发 3 张公共牌，即 Flop 翻牌

	error_riverboat = managers.TexasPokerPlayManager.DoBet(player_1, 100)    // 闲家先说话，Bet 下注
	error_riverboat = managers.TexasPokerPlayManager.DoBet(player_0, 100)    // 下注平衡，发出第 4 张公共牌，即 Turn 转牌

	error_riverboat = managers.TexasPokerPlayManager.DoBet(player_1, 100)    // Bet 下注
	error_riverboat = managers.TexasPokerPlayManager.DoBet(player_0, 200)    // Raise 加注
	error_riverboat = managers.TexasPokerPlayManager.DoBet(player_1, 100)    // Call 跟注
	error_riverboat = managers.TexasPokerPlayManager.DoBet(player_0, 0)    // Check 过牌，发出第 5 张公共牌，即 River 河牌

	error_riverboat = managers.TexasPokerPlayManager.DoBet(player_1, 0)    // Check 过牌
	error_riverboat = managers.TexasPokerPlayManager.DoBet(player_0, 0)    // Check 过牌

	// Showdown 结算，River 轮的最后一次动作 Check 或 Call ，一旦动作完成且所有玩家筹码相等，riverboat 引擎会自动进入 Showdown 摊牌阶段并结算底池

	log.Debug("My: 上帝的视角")
	log.Debug( "My: managers.TexasPokerPlayManager.GetOmniView() => " + managers.TexasPokerPlayManager.GetOmniView() )

	log.Debug("My: player_0 视角")
	log.Debug( "My: managers.TexasPokerPlayManager.GetPlayerView(player_0) => " + 
	           managers.TexasPokerPlayManager.GetPlayerView(player_0) )

	if error_riverboat != nil {
        log.Debug("My: error_riverboat => ", error_riverboat)
    }

	agent.WriteMsg(&msg.ClubDeZhouLogOnRsp{    // 给发送者回应一个消息
		NRlt: proto.Int32(0),
	})

	log.Debug("My: HandleRequestClubTexasLogin 已响应")
}