package managers

import (
	"time"

	"github.com/mlange-42/ark/ecs"
	"github.com/name5566/leaf/log"

	"github.com/alexclewontin/riverboat" // For the base library
	// "github.com/alexclewontin/riverboat/eval"    // For direct access to the hand evaluation module

	"server/texas_poker/components"
	"server/utilities"
)

var TexasPokerPlayManager = &struct_texas_play{}    // 德州扑克玩法管理器

type struct_texas_play struct {    // 德州扑克玩法结构体
	ecs_world *ecs.World    // ECS 世界的指针
	ecs_entity_texas ecs.Entity    // ECS 实体
	ecs_map_room_info ecs.Map[components.EcsComponentTexasPokerRoomInfo]    // ECS 的 Map 存取器
}

func (struct_play *struct_texas_play) InitTexasPokerPlay(ecs_world *ecs.World) {    // 初始化德州扑克玩法管理器

    struct_play.ecs_world = ecs_world    // 注入外部传入的 ECS 世界实例
	struct_play.ecs_map_room_info = *ecs.NewMap[components.EcsComponentTexasPokerRoomInfo](ecs_world)    // 初始化 ECS 组件访问器

	log.Debug("My: 德州扑克玩法管理器，初始化已成功")
}

func (struct_play *struct_texas_play) SetTexasPokerGame(entity *ecs.Entity) {    // 设置房间实体的德州游戏实例
	struct_play.ecs_entity_texas = *entity    // 注入外部传入的实体
	texas_poker_room_info := struct_play.check_lock_room_info()    // 检查并加锁
	if nil == texas_poker_room_info{ return }
	defer texas_poker_room_info.MutexRoomInfo.Unlock()

	if nil == texas_poker_room_info.TexasPokerGame {
		texas_poker_room_info.TexasPokerGame = riverboat.NewGame()
		texas_poker_room_info.TimeoutSeconds = 30    // 初始化超时配置
		texas_poker_room_info.LastActionTime = time.Now().Unix()
	} else {
		log.Debug("My: 房间实体的德州游戏实例，已存在")
	}

	log.Debug("My: 设置房间实体的德州游戏实例，已成功")
}

func (struct_play *struct_texas_play) GetTexasPokerGame() (game *riverboat.Game) {    // 获取房间实体的德州游戏实例
	texas_poker_room_info := struct_play.ecs_map_room_info.Get(struct_play.ecs_entity_texas)    // 从房间实体中获取房间信息组件

	if nil == texas_poker_room_info {
        log.Debug("My: Entity does not have EcsComponentTexasPokerRoomInfo component")

        return nil
    }

	if nil == texas_poker_room_info.TexasPokerGame {
		log.Debug("My: 房间实体的德州游戏实例，不存在")

		return nil
	}

	texas_poker_game := texas_poker_room_info.TexasPokerGame

	// log.Debug("My: 获取房间实体的德州游戏实例，已成功")

	return texas_poker_game
}

func (struct_play *struct_texas_play) DoAddPlayer(user_id string) uint {    // 添加玩家到游戏
	log.Debug("My: DoAddPlayer")

	texas_poker_room_info := struct_play.check_lock_room_info()    // 检查并加锁
	if nil == texas_poker_room_info{ return 0}
	defer texas_poker_room_info.MutexRoomInfo.Unlock()

	if nil == texas_poker_room_info.MapUsersPlayers {
	    texas_poker_room_info.MapUsersPlayers = make(map[string]uint)    // 初始化 UserId 与 Player 索引的映射
	}

	player_index := struct_play.GetTexasPokerGame().AddPlayer()

	texas_poker_room_info.MapUsersPlayers[user_id] = player_index    // 添加 UserId 与 Player 索引的映射

	log.Debug( "My: texas_poker_room_info.MapUsersPlayers[%s] => %d", user_id, texas_poker_room_info.MapUsersPlayers[user_id] )

	return player_index
}

func (struct_play *struct_texas_play) DoBuyIn(player uint, data uint) error {    // 玩家买入筹码
	texas_poker_room_info := struct_play.check_lock_room_info()    // 检查并加锁
	if nil == texas_poker_room_info{ return nil}
	defer texas_poker_room_info.MutexRoomInfo.Unlock()

	error_riverboat := riverboat.BuyIn(struct_play.GetTexasPokerGame(), player, data)

	return error_riverboat
}

func (struct_play *struct_texas_play) DoToggleReady(player uint, data uint) error {    // 玩家准备就绪
	texas_poker_room_info := struct_play.check_lock_room_info()    // 检查并加锁
	if nil == texas_poker_room_info{ return nil}
	defer texas_poker_room_info.MutexRoomInfo.Unlock()

	error_riverboat := riverboat.ToggleReady(struct_play.GetTexasPokerGame(), player, 0)

	return error_riverboat
}

func (struct_play *struct_texas_play) DoDeal(player uint, data uint) error {    // 发底牌，PreFlop 翻牌前
	texas_poker_room_info := struct_play.check_lock_room_info()    // 检查并加锁
	if nil == texas_poker_room_info{ return nil}
	defer texas_poker_room_info.MutexRoomInfo.Unlock()

	error_riverboat := riverboat.Deal(struct_play.GetTexasPokerGame(), player, data)

	return error_riverboat
}

func (struct_play *struct_texas_play) DoBet(player uint, data uint) error {    // 玩家下注动作
	log.Debug("My: DoBet")

	texas_poker_room_info := struct_play.check_lock_room_info()    // 检查并加锁
	if nil == texas_poker_room_info{ return nil}
	defer texas_poker_room_info.MutexRoomInfo.Unlock()

	error_riverboat := riverboat.Bet(struct_play.GetTexasPokerGame(), player, data)

	if nil == error_riverboat {
		struct_play.reset_timer(texas_poker_room_info)    // 下注成功后，重置上次动作时间
	}

	return error_riverboat
}

func (struct_play *struct_texas_play) GetOmniView() string {    // 获取上帝视角游戏状态数据
	texas_poker_room_info := struct_play.check_lock_room_info()    // 检查并加锁
	if nil == texas_poker_room_info{ return ""}
	defer texas_poker_room_info.MutexRoomInfo.Unlock()

	god_view := struct_play.GetTexasPokerGame().GenerateOmniView()
    string_json_god_view := utilities.FormatJson(god_view)

	return string_json_god_view
}

func (struct_play *struct_texas_play) GetPlayerView(player uint) string {    // 获取玩家视角游戏状态数据
	texas_poker_room_info := struct_play.check_lock_room_info()    // 检查并加锁
	if nil == texas_poker_room_info{ return ""}
	defer texas_poker_room_info.MutexRoomInfo.Unlock()

	player_view := struct_play.GetTexasPokerGame().GeneratePlayerView(player)
	string_json_player_view := utilities.FormatJson(player_view)

	return string_json_player_view
}

func (struct_play *struct_texas_play) GetGameStage() riverboat.GameStage {    // 获取阶段 PreFlop 、Flop 、Turn 、River 、Showdown
	texas_poker_room_info := struct_play.check_lock_room_info()    // 检查并加锁
	if nil == texas_poker_room_info{ return 0}
	defer texas_poker_room_info.MutexRoomInfo.Unlock()

	return struct_play.GetTexasPokerGame().GenerateOmniView().Stage
}

func (struct_play *struct_texas_play) reset_timer(texas_poker_room_info *components.EcsComponentTexasPokerRoomInfo) {
	texas_poker_room_info.LastActionTime = time.Now().Unix()

	// log.Debug("My: texas_poker_room_info.LastActionTime => ", texas_poker_room_info.LastActionTime)
}    // 内部辅助函数，重置上次动作时间，显示传入组件指针，协程安全

func TexasPokerUpdateSystem(ecs_world *ecs.World) {    // ECS 系统，TexasPokerPlayManager 房间定时器逻辑
	// log.Debug("My: TexasPokerUpdateSystem")

	filter := ecs.NewFilter1[components.EcsComponentTexasPokerRoomInfo](ecs_world)    // 创建过滤器，匹配所有拥有房间信息组件的实体
	query := filter.Query()

	for query.Next() {    // 遍历所有匹配的房间，ECS 的 Query 非常快，即使有几千个房间，也不会造成 CPU 压力
	    texas_poker_room_info := query.Get()    // 从实体中获取组件
		
		if nil == texas_poker_room_info || nil == texas_poker_room_info.TexasPokerGame {
			continue
		}
	
		TexasPokerPlayManager.DoTimeoutCheck(texas_poker_room_info)    // 执行超时检查
	}
}

func (struct_play *struct_texas_play) DoTimeoutCheck(texas_poker_room_info *components.EcsComponentTexasPokerRoomInfo) {
	
	texas_poker_room_info.MutexRoomInfo.Lock()    // 加锁，防止检查时，玩家手动下注，导致状态冲突
	defer texas_poker_room_info.MutexRoomInfo.Unlock()

	god_view := struct_play.GetTexasPokerGame().GenerateOmniView()    // 获取上帝视角
	
	if 1 >= god_view.Stage {    // 非游戏进行时，1 为 PreDeal 发牌前（准备阶段，尚未发底牌）
		struct_play.reset_timer(texas_poker_room_info)    // 持续刷新时间戳，防止游戏瞬间超时

		// log.Debug("My: 非游戏进行时")

		return
	}

	now := time.Now().Unix()
	elapsed := now - texas_poker_room_info.LastActionTime    // 检查是否超时
	
	if elapsed >= texas_poker_room_info.TimeoutSeconds {
		current_player := uint(god_view.ActionNum)    // 确定当前行动人
		log.Debug("My: 房间 %s 玩家 %d 操作超时，执行自动弃牌", texas_poker_room_info.RoomId, current_player)

		error_riverboat := riverboat.Fold(struct_play.GetTexasPokerGame(), current_player, 0)    // 执行自动弃牌

		if nil != error_riverboat {
			log.Error("My: error_riverboat => %v", error_riverboat)
		}

		struct_play.reset_timer(texas_poker_room_info)    // 重置计时器，交给下一位玩家
	}
}    // Timeout 计时器检测函数，显示传入组件指针，协程安全

func (struct_play *struct_texas_play) check_lock_room_info() *components.EcsComponentTexasPokerRoomInfo {    // 检查并加锁
	texas_poker_room_info := struct_play.ecs_map_room_info.Get(struct_play.ecs_entity_texas)    // 从房间实体中获取房间信息组件

	if nil == texas_poker_room_info {
        log.Debug("My: Entity does not have EcsComponentTexasPokerRoomInfo component")

        return nil
    }

	texas_poker_room_info.MutexRoomInfo.Lock()    // 加锁

	return texas_poker_room_info
}

func TestTexasPokerGame() {    // 测试，模拟一个完整的两人德州扑克游戏流程
	texas_game := riverboat.NewGame()

	player_0 := texas_game.AddPlayer()    // 添加玩家到游戏，下标 0
	player_1 := texas_game.AddPlayer()

	error_riverboat := riverboat.BuyIn(texas_game, player_0, 1000)    // 玩家买入筹码
	error_riverboat = riverboat.BuyIn(texas_game, player_1, 1000)

	error_riverboat = riverboat.ToggleReady(texas_game, player_0, 0)    // 玩家准备就绪
	error_riverboat = riverboat.ToggleReady(texas_game, player_1, 0)

	log.Debug("My: 上帝的视角")
	god_view := texas_game.GenerateOmniView()
	log.Debug( "My: utilities.FormatJson( texas_game.GenerateOmniView() ) => " + utilities.FormatJson(god_view) )

	log.Debug("My: 小盲的注额 => %d, 大盲的注额 => %d", god_view.Config.SmallBlind, god_view.Config.BigBlind)

	error_riverboat = riverboat.Deal(texas_game, player_0, 0)    // player_0 是庄家，引擎根据 Config 扣除小盲 10，大盲 25 ，发底牌，PreFlop 翻牌前

	log.Debug("My: player_0 的视角")
	log.Debug( "My: utilities.FormatJson( texas_game.GeneratePlayerView(player_0) ) =>")
	log.Debug( utilities.FormatJson( texas_game.GeneratePlayerView(player_0) ) )

	log.Debug("My: 上帝的视角")
	god_view = texas_game.GenerateOmniView()
	log.Debug( "My: utilities.FormatJson( texas_game.GenerateOmniView() ) => " + utilities.FormatJson(god_view) )

	error_riverboat = riverboat.Bet(texas_game, player_0, 15)    // player_0 是庄家，也是小盲(下 10)，需要 Call (跟注 15)
	error_riverboat = riverboat.Bet(texas_game, player_1, 0)    // player_1 是大盲(下 25)，Check (下 0) ，下注平衡，引擎自动发 3 张公共牌，即 Flop 翻牌

	error_riverboat = riverboat.Bet(texas_game, player_1, 100)    // 闲家先说话，Bet 下注
	error_riverboat = riverboat.Bet(texas_game, player_0, 100)    // 下注平衡，发出第 4 张公共牌，即 Turn 转牌

	error_riverboat = riverboat.Bet(texas_game, player_1, 100)

	god_view = texas_game.GenerateOmniView()    // 最新的上帝视角游戏状态
	log.Debug("My: 当前的阶段 => %v, 当前该谁推动 => %d", god_view.Stage, god_view.ActionNum)

	error_riverboat = riverboat.Bet(texas_game, player_0, 200)    // Raise 加注
	error_riverboat = riverboat.Bet(texas_game, player_1, 100)    // Call 跟注
	error_riverboat = riverboat.Bet(texas_game, player_0, 0)    // Check 过牌，发出第 5 张公共牌，即 River 河牌

	error_riverboat = riverboat.Bet(texas_game, player_1, 0)    // Check 过牌
	error_riverboat = riverboat.Bet(texas_game, player_0, 0)    // Check 过牌

	// error_riverboat = riverboat.Fold(texas_game, player_1, 0)    // Fold 弃牌
	// error_riverboat = riverboat.Bet(texas_game, player_1, 675)    // AllIn 全下
	// error_riverboat = riverboat.Bet(texas_game, player_0, 675)    // AllIn 全下

	if error_riverboat != nil {
        log.Debug("My: error_riverboat => ", error_riverboat)
    }

	// Showdown 结算，River 轮的最后一次动作 Check 或 Call ，一旦动作完成且所有玩家筹码相等，riverboat 引擎会自动进入 Showdown 摊牌阶段并结算底池

	log.Debug("My: 上帝的视角")
	god_view = texas_game.GenerateOmniView()    // g.GenerateOmniView() 会显示所有人的手牌和游戏最终状态，包含 Winners 信息
	log.Debug( "My: utilities.FormatJson( texas_game.GenerateOmniView() ) => " + utilities.FormatJson(god_view) )
	log.Debug("My: 结算后，player_0 的筹码 god_view.Players[player_0].Stack => %d", god_view.Players[player_0].Stack)    // 打印玩家筹码余额
	log.Debug("My: 结算后，player_1 的筹码 god_view.Players[player_1].Stack => %d", god_view.Players[player_1].Stack)

    log.Debug("My: 打印公共牌 Community Cards")

	for i, card := range god_view.CommunityCards {
		log.Debug("My: 索引 %d => %v", i, card)    // Card 对象可以直接打印
	}

    log.Debug("My: 所有玩家手牌")

	for i, player := range god_view.Players {
		log.Debug("My: 玩家 %d => ", i)

		for _, card := range player.Cards {
			log.Debug("[%v] ", card)
		}
	}

	log.Debug("My: 打印 Winners 赢家信息")

	for i, pot := range god_view.Pots {
		log.Debug("My: 底池 => %d ，金额 => %d", i, pot.Amt)
		log.Debug("My: 赢家玩家编号 => %v", pot.WinningPlayerNums)
		log.Debug("My: 获胜的牌组 => %v", pot.WinningHand)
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