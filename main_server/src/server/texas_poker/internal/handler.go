package internal

import (
	"reflect"

	"github.com/mlange-42/ark/ecs"
	"github.com/name5566/leaf/log"

	"server/conf"
	"server/msg"
	"server/texas_poker/components"
	"server/texas_poker/internal/logics"
	"server/texas_poker/managers"
	"server/utilities"
)

var (
	local_host = conf.Server.LocalHost    // 本机服务地址

	my_sql_gorm = utilities.SingletonMySQL()    // MySQL 全局客户端单例
	redis_client = utilities.SingletonRedis()    // Redis 全局客户端单例
	client_consul, error_consul = utilities.SingletonConsul()    // Consul 全局客户端单例

	EcsWorld *ecs.World = ecs.NewWorld()    // ECS World 实例
)

func handler(m any, h any) {
	skeleton.RegisterChanRPC(reflect.TypeOf(m), h)
}

func init() {    // 初始化模块，定义接口
	if false == conf.Server.TexasPokerModuleIsRun {    // 根据配置决定是否运行 texas_poker 模块

        return
	}

    log.Debug("My: 包已成功导入，texas_poker -> handler -> init()")

    managers.TexasPokerRoomsManager.InitTexasPokerRoom(EcsWorld)    // 初始化德州扑克房间管理器，关联 EcsWorld
	managers.TexasPokerPlayManager.InitTexasPokerPlay(EcsWorld)    // 初始化德州扑克玩法管理器，关联 EcsWorld
	
	handler(&msg.CurrentGameQuerryReq{}, logics.HandleRequestCurrentGameQuery)    // 接口，关联查询玩家当前正在玩的游戏请求和处理函数
	handler(&msg.ClubDeZhouLogOnReq{}, logics.HandleRequestClubTexasLogin)    // 接口，关联德州扑克登录请求和处理函数
	handler(&msg.ChatLogonReq{}, logics.HandleRequestChatLogin)    // 接口，关联聊天登录请求和处理函数

	// test_texas_poker_play()    // 测试，德州扑克房间管理器和德州扑克玩法管理器，实现德州扑克游戏流程
	// managers.TestTexasPokerGame()    // 测试，模拟一个完整的两人德州扑克游戏流程
}

func test_texas_poker_play() {    // 测试德州扑克玩法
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

	/*
	GameStage 说明
	1    PreDeal    发牌前（准备阶段，尚未发底牌）
	2    PreFlop    翻牌前（已发底牌，首轮下注）
	3    Flop    翻牌圈（3 张公共牌）
	4    Turn    转牌圈（4 张公共牌）
	5    River    河牌圈（5 张公共牌）
	*/
}