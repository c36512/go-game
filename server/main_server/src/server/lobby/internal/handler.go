package internal

import (
	"context"
	l "log"
	"reflect"
	"strconv"
	"sync"
	"time"
	"unsafe"

	"github.com/mlange-42/ark/ecs"
	"github.com/name5566/leaf/gate"
	"github.com/name5566/leaf/log"

	"google.golang.org/protobuf/proto"

	"server/conf"
	"server/lobby/components"
	"server/lobby/internal/logics"
	"server/lobby/models"
	"server/msg"
	"server/utilities"
)

var (
	local_host = conf.Server.LocalHost // 本机服务地址

	my_sql_gorm                 = utilities.SingletonMySQL()  // MySQL 全局客户端单例
	redis_client                = utilities.SingletonRedis()  // Redis 全局客户端单例
	client_consul, error_consul = utilities.SingletonConsul() // Consul 全局客户端单例

	nick_name = ""
	user_id   = proto.Int32(0)
)

func init() {
	// handler(&msg.Hello{}, handleHello)    // 向当前模块（game 模块）注册 Hello 消息的消息处理函数 handleHello

	log.Debug("My: lobby -> handler -> init()")

	handler(&msg.Test{}, handle_test) // 向当前模块（game 模块）注册消息处理函数
	handler(&msg.Demo{}, logics.HandleDemo)
	handler(&msg.HeartbeatRequest{}, handle_request_heartbeat)                       // 关联心跳包请求和处理函数
	handler(&msg.Ruq_Logon{}, logics.HandleRequesUserLogin)                          // 关联用户登录请求和处理函数
	handler(&msg.LogonReq{}, handle_request_login_lobby)                             // 关联登录大厅请求和处理函数
	handler(&msg.ClubChatAppKeyReq{}, handle_request_club_chat_app_key)              // 关联俱乐部聊天 APPkey 请求和处理函数
	handler(&msg.ClubSGetUserClubListReq{}, handle_request_clubs_get_user_club_list) // 关联获取用户的俱乐部列表请求和处理函数
	handler(&msg.HelpInfoReq{}, handle_request_help_info)                            // 关联帮助信息请求和处理函数
	handler(&msg.BeforeLoadScenceReq{}, handle_request_before_load_scene)            // 关联前端加载游戏场景前，预查询请求和处理函数
	handler(&msg.ClubSLogOnReq{}, handle_request_clubs_login)                        // 关联俱乐部登陆请求和处理函数
	handler(&msg.ClubSUserRedDotReq{}, handle_request_clubs_user_red_dot)            // 关联用户红点数据请求和处理函数
	handler(&msg.ClubSUserInfoReq{}, handle_request_clubs_user_info)                 // 关联用户个人信息请求和处理函数
	handler(&msg.ClubSGetClubConfigReq{}, handle_request_clubs_get_club_config)      // 关联获取俱乐部相关配置请求和处理函数
	handler(&msg.ClubSGetTableListReq{}, handle_request_clubs_get_table_list)        // 关联俱乐部牌桌列表请求和处理函数

	logger, error_log := log.New("release", "", l.LstdFlags) // 日志的级别，debug 、release 、error 、fatal

	if error_log != nil {
		log.Debug("My: error_log => %v", error_log)
	}

	defer logger.Close()

	// log.Export(logger)    // 关闭调试日志

	utilities.AgentServiceRegister() // 注册服务到 Consul
}

func handler(m interface{}, h interface{}) {
	skeleton.RegisterChanRPC(reflect.TypeOf(m), h)
}

func handleHello(args []interface{}) {
	m := args[0].(*msg.Hello) // 收到的消息
	a := args[1].(gate.Agent) // 消息的发送者

	log.Debug("hello %v", m.Name) // 输出收到的消息内容

	a.WriteMsg(&msg.Hello{ // 给发送者回应一个消息
		Name: "client",
	})
}

func handle_test(args []interface{}) {
	message := args[0].(*msg.Test) // 收到的消息
	agent := args[1].(gate.Agent)  // 消息的发送者

	log.Debug("My: handle_test 收到 message.GetText() => %v", message.GetText()) // 输出收到的消息内容

	agent.WriteMsg(&msg.Test{ // 给发送者回应一个消息
		Text: proto.String("欢迎，" + message.GetText()),
	})

	log.Debug("My: handle_test 已响应")
}

func handle_request_heartbeat(args []interface{}) {
	// message := args[0].(*msg.HeartbeatRequest)    // 收到的消息
	agent := args[1].(gate.Agent) // 消息的发送者

	// log.Debug("My: handle_request_heartbeat 收到 message => %v", message)    // 输出收到的消息内容

	agent.WriteMsg(&msg.HeartbeatResponse{}) // 给发送者回应一个消息

	// log.Debug("My: handle_request_heartbeat 已响应")
}

func handle_request_login_lobby(args []interface{}) {
	message := args[0].(*msg.LogonReq) // 收到的消息
	agent := args[1].(gate.Agent)      // 消息的发送者

	log.Debug("My: handle_request_login_lobby 收到 message => %v", message) // 输出收到的消息的内容

	var wait_group sync.WaitGroup

	wait_group.Add(1)
	go get_my_sql_user_data(&wait_group)
	wait_group.Wait() // 等待协程完成

	wait_group.Add(1)
	go get_redis_user_data(&wait_group)
	wait_group.Wait() // 等待协程完成

	faceID := "1"
	timeStr := "2025-12-23 16:18:59"

	ecs_map_user_id := ecs.NewMap[components.EcsComponentUserId](logics.EcsWorld)

	user_data := args[1].(gate.Agent).UserData() // 从 Agent 上获取实体

	if entity, ok := user_data.(ecs.Entity); ok { // 类型断言，将 interface{} 转换为 ecs.Entity

		component_user_id := ecs_map_user_id.Get(entity) // 获取组件指针

		if nil != component_user_id {
			log.Debug("My: component_user_id.UserId => " + component_user_id.UserId)

			value_64, error_parse := strconv.ParseInt(component_user_id.UserId, 10, 32)

			if error_parse != nil {
				log.Debug("My: 解析用户 ID 错误 => ", error_parse)
			}

			value_32 := int32(value_64)
			user_id = &value_32
		}
	} else {
		log.Debug("My: UserData 中存储的不是 ecs.Entity 类型")
	}

	userInfo := &msg.LogonRsp_UserInfo{ // 创建用户信息
		NUserID:   user_id,
		NSex:      proto.Int32(0),
		NGold:     proto.Float64(200000),
		SNickName: &nick_name,
		SFaceID:   &faceID,
		NVisitor:  proto.Int32(2),
		STime:     &timeStr,
	}

	gamePath1 := "live-Texas"
	version1 := "1.0.0.0"
	md5File1 := `{"bundle":"b52e6","langs":{"en":"b52e6","th":"b52e6","zh_tw":"b52e6","vi":"b52e6","kh":"b52e6","id":"b52e6"}}`

	gameItem1 := &msg.GameListNotify_GameItem{ // 创建游戏项
		NGameId:      proto.Int32(125),
		NGameOrder:   proto.Int32(0),
		NGameStatus:  proto.Int32(0),
		SIconUrl:     proto.String(""),
		SGamePath:    &gamePath1,
		SVersion:     &version1,
		SZipFilePath: proto.String(""),
		SMD5FilePath: &md5File1,
		NPeople:      proto.Int32(0),
	}

	gamePath2 := "live-shortTexas"
	version2 := "1.0.0.0"
	md5File2 := `{"bundle":"73048","langs":{"en":"73048","th":"73048","zh_tw":"73048","vi":"73048","kh":"73048","id":"73048"}}`

	gameItem2 := &msg.GameListNotify_GameItem{ // 创建游戏项
		NGameId:      proto.Int32(175),
		NGameOrder:   proto.Int32(0),
		NGameStatus:  proto.Int32(0),
		SIconUrl:     proto.String(""),
		SGamePath:    &gamePath2,
		SVersion:     &version2,
		SZipFilePath: proto.String(""),
		SMD5FilePath: &md5File2,
		NPeople:      proto.Int32(0),
	}

	errStr := ""

	gameList := &msg.GameListNotify{ // 创建游戏列表
		ArrGameItems: []*msg.GameListNotify_GameItem{gameItem1, gameItem2},
		NErrCode:     proto.Int32(0),
		SErrStr:      &errStr,
	}

	result := int32(0)
	lastClubId := int32(17)
	extraConfig := `{"gold_display":true}`

	login_response := &msg.LogonRsp{ // 创建登录响应
		NResult:             &result,
		TUserInfo:           userInfo,
		TGameList:           gameList,
		NLastClubId:         &lastClubId,
		TExtraConfigureInfo: &extraConfig,
	}

	log.Debug("My: unsafe.Sizeof(login_response) => ", unsafe.Sizeof(login_response))

	agent.WriteMsg(login_response) // 给发送者回应一个消息

	game_list_notify := &msg.GameListNotify{
		ArrGameItems: []*msg.GameListNotify_GameItem{
			{
				NGameId:      proto.Int32(125),
				NGameOrder:   proto.Int32(0),
				NGameStatus:  proto.Int32(0),
				SIconUrl:     proto.String(""),
				SGamePath:    proto.String("live-Texas"),
				SVersion:     proto.String("1.0.0.0"),
				SZipFilePath: proto.String(""),
				SMD5FilePath: proto.String(`{"bundle":"b52e6","langs":{"en":"b52e6","th":"b52e6","zh_tw":"b52e6","vi":"b52e6",
				                                                       "kh":"b52e6","id":"b52e6"}}`),
				NPeople: proto.Int32(0),
			},
			{
				NGameId:      proto.Int32(175),
				NGameOrder:   proto.Int32(0),
				NGameStatus:  proto.Int32(0),
				SIconUrl:     proto.String(""),
				SGamePath:    proto.String("live-shortTexas"),
				SVersion:     proto.String("1.0.0.0"),
				SZipFilePath: proto.String(""),
				SMD5FilePath: proto.String(`{"bundle":"73048","langs":{"en":"73048","th":"73048","zh_tw":"73048","vi":"73048",
				                                                       "kh":"73048","id":"73048"}}`),
				NPeople: proto.Int32(0),
			},
		},
		NErrCode: proto.Int32(0),
		SErrStr:  proto.String(""),
	}

	agent.WriteMsg(game_list_notify) // 给发送者回应一个消息

	log.Debug("My: handle_request_login_lobby 已响应")
}

func handle_request_club_chat_app_key(args []interface{}) {
	message := args[0].(*msg.ClubChatAppKeyReq) // 收到的消息
	agent := args[1].(gate.Agent)               // 消息的发送者

	log.Debug("My: handle_request_club_chat_app_key 收到 message => %v", message) // 输出收到的消息内容

	agent.WriteMsg(&msg.ClubChatAppKeyRsp{ // 给发送者回应一个消息
		SAppKey: proto.String("a4e8f856c04e77d2261cdd540e561c40"),
	})

	log.Debug("My: handle_request_club_chat_app_key 已响应")
}

func handle_request_clubs_get_user_club_list(args []interface{}) {
	message := args[0].(*msg.ClubSGetUserClubListReq) // 收到的消息
	agent := args[1].(gate.Agent)                     // 消息的发送者

	log.Debug("My: handle_request_clubs_get_user_club_list 收到 message => %v", message) // 输出收到的消息内容

	club := &msg.ClubSItem{
		NClubId:   proto.Int32(0),
		SClubName: proto.String("SGFsbA=="), // Base64 编码的俱乐部名称
		NMaster:   proto.Int32(0),
	} // 创建俱乐部项

	clubs_get_user_club_list_response := &msg.ClubSGetUserClubListResp{
		ArrClub:  []*msg.ClubSItem{club},
		NPage:    proto.Int32(1),
		NAllPage: proto.Int32(1),
	} // 创建俱乐部列表响应

	agent.WriteMsg( // 给发送者回应一个消息
		clubs_get_user_club_list_response,
	)

	log.Debug("My: handle_request_clubs_get_user_club_list 已响应")
}

func handle_request_help_info(args []interface{}) {
	message := args[0].(*msg.HelpInfoReq) // 收到的消息
	agent := args[1].(gate.Agent)         // 消息的发送者

	log.Debug("My: handle_request_help_info 收到 message => %v", message) // 输出收到的消息内容

	agent.WriteMsg(&msg.HelpInfoRsp{
		SUiType:     proto.String(""),
		NInfoDetail: proto.String(""),
	}) // 给发送者回应一个消息

	log.Debug("My: handle_request_help_info 已响应")
}

func handle_request_before_load_scene(args []interface{}) {
	message := args[0].(*msg.BeforeLoadScenceReq) // 收到的消息
	agent := args[1].(gate.Agent)                 // 消息的发送者

	log.Debug("My: handle_request_before_load_scene 收到 message => %v", message) // 输出收到的消息内容

	agent.WriteMsg(&msg.BeforeLoadScenceRsp{ // 给发送者回应一个消息
		NResult: proto.Int32(300),
		SErrStr: proto.String("房间已关闭"),
	})

	log.Debug("My: handle_request_before_load_scene 已响应")
}

func handle_request_clubs_login(args []interface{}) {
	message := args[0].(*msg.ClubSLogOnReq) // 收到的消息
	agent := args[1].(gate.Agent)           // 消息的发送者

	log.Debug("My: handle_request_clubs_login 收到 message => %v", message) // 输出收到的消息内容

	response_clubs_login := &msg.ClubSLogOnResp{
		NRlt:    proto.Int32(0),
		SErrStr: proto.String("success"),
		TScence: &msg.ClubSScene{
			NClubId:   proto.Int32(0),
			SClubName: proto.String("SGFsbA=="),
			NClubGold: proto.Float64(0),
			TMyself: &msg.ClubSUser{
				NUserId:           proto.Int32(14000038),
				SFaceId:           proto.String("1"),
				SName:             proto.String("VklQMDM4ODIyMg=="),
				NSex:              proto.Int32(0),
				NClubId:           proto.Int32(17),
				SShopAcc:          proto.String("demodemo"),
				NIdentify:         proto.Int32(0),
				NContribution:     proto.Float64(0),
				SPower:            proto.String(`[{"nPowerType":1,"isOpen":false},{"nPowerType":2,"isOpen":false},{"nPowerType":3,"isOpen":false}]`),
				NGold:             proto.Float64(200000),
				NClubGold:         proto.Float64(0),
				NWeekCount:        proto.Int32(0),
				NGoldContribution: proto.Float64(0),
			},
			NIncome:       proto.Float64(0),
			NTodayIncome:  proto.Float64(0),
			NMaxUserCnt:   proto.Int32(999),
			NClubTax:      proto.Int32(0),
			NInsuranceTax: proto.Int32(0),
			NCanSearch:    proto.Int32(0),
			NCanApply:     proto.Int32(0),
			TMasterInfo: &msg.ClubSUser{
				NUserId:  proto.Int32(0),
				SFaceId:  proto.String(""),
				SName:    proto.String(""),
				NSex:     proto.Int32(0),
				NClubId:  proto.Int32(17),
				SShopAcc: proto.String(""),
			},
			IsUseGold:                proto.Bool(true),
			IsUserClubGold:           proto.Bool(false),
			NGold:                    proto.Float64(0),
			NGoldIncome:              proto.Float64(0),
			NGoldTodayIncome:         proto.Float64(0),
			SClubConfig:              proto.String(`{"nMaxUserCnt":999,"IsOpenHall":true,"nUserApplyClubGoldCnt":5,"IsNeedAndroidInHall":false,"IsUseGold":true,"nUserOpenHallCnt":20,"nUserCreateClubCnt":3,"nInsuranceTax":1000,"nUserOpenClubCnt":20,"nClubTax":950,"IsUserClubGold":true,"IsNeedAndroidInClub":false,"IsOpenClub":false,"nUserApplyClubCnt":5,"IsManchu":false,"IsCanCreateHallTable":false,"arrOpenGameId":{}}`),
			NAdertisementGoldLeftCnt: proto.Int32(0),
		},
		IfBinging: proto.Int32(0),
	}

	agent.WriteMsg(response_clubs_login) // 给发送者回应一个消息

	log.Debug("My: handle_request_clubs_login 已响应")
}

func handle_request_clubs_user_red_dot(args []interface{}) {
	message := args[0].(*msg.ClubSUserRedDotReq) // 收到的消息
	agent := args[1].(gate.Agent)                // 消息的发送者

	log.Debug("My: handle_request_clubs_user_red_dot 收到 message => %v", message) // 输出收到的消息内容

	array_redot := []*msg.ClubSRedotData{
		{NType: proto.Int32(1), NCount: proto.Int32(0)},
		{NType: proto.Int32(2), NCount: proto.Int32(0)},
	}

	agent.WriteMsg(&msg.ClubSUserRedDotResp{ // 给发送者回应一个消息
		ArrRedot: array_redot,
	})

	log.Debug("My: handle_request_clubs_user_red_dot 已响应")
}

func handle_request_clubs_user_info(args []interface{}) {
	message := args[0].(*msg.ClubSUserInfoReq) // 收到的消息
	agent := args[1].(gate.Agent)              // 消息的发送者

	log.Debug("My: handle_request_clubs_user_info 收到 message => %v", message) // 输出收到的消息内容

	resonse_clubs_user_info := &msg.ClubSUserInfoResp{
		NRlt:    proto.Int32(0),
		SErrStr: proto.String("success"),
		TUserInfo: &msg.ClubSUserInfo{
			NUserId:          proto.Int32(14000038),
			SFaceId:          proto.String("1"),
			SName:            proto.String("VklQMDM4ODIyMg=="), // Base64编码的昵称
			NSex:             proto.Int32(0),
			NGold:            proto.Float64(200000),
			STime:            proto.String("2025-12-23 16:18:59"),
			SPhone:           proto.String(""),
			NAllCount:        proto.Int32(0),
			NMaxProfit:       proto.Float64(0),
			SPersonality:     proto.String(""),
			NHandCount:       proto.Int32(0),
			NMaxHandProfit:   proto.Float64(0),
			NVip:             proto.Int32(0),
			NExp:             proto.Int32(0),
			NGloryLevel:      proto.Int32(0),
			NLevelStart:      proto.Int32(0),
			NOpenProtection:  proto.Int32(0),
			NWithDrawGold:    proto.Float64(0),
			NNotWithDrawGold: proto.Float64(200000),
			NReviewedGold:    proto.Int32(0),
			NExchangeRate:    proto.Float64(1),
			NTransSwitch:     proto.Int32(0),
			SMail:            proto.String(""),
			NFreeCount:       proto.Int32(1),
			NPrice:           proto.Float64(0),
		},
	}

	agent.WriteMsg(resonse_clubs_user_info) // 给发送者回应一个消息

	log.Debug("My: handle_request_clubs_user_info 已响应")
}

func handle_request_clubs_get_club_config(args []interface{}) {
	message := args[0].(*msg.ClubSGetClubConfigReq) // 收到的消息
	agent := args[1].(gate.Agent)                   // 消息的发送者

	log.Debug("My: handle_request_clubs_get_club_config 收到 message => %v", message) // 输出收到的消息内容

	agent.WriteMsg(&msg.ClubSGetClubConfigResp{ // 给发送者回应一个消息
		SClubConfig: proto.String(""),
	})

	log.Debug("My: handle_request_clubs_get_club_config 已响应")
}

func handle_request_clubs_get_table_list(args []interface{}) {
	message := args[0].(*msg.ClubSGetTableListReq) // 收到的消息
	agent := args[1].(gate.Agent)                  // 消息的发送者

	log.Debug("My: handle_request_clubs_get_table_list 收到 message => %v", message) // 输出收到的消息内容

	response_clubs_get_table_list := &msg.ClubSGetTableListResp{
		NClubId: proto.Int32(17),
		ArrTableInfo: []string{
			`{"sTableName":"MS04NjU=","nSmallBlind":0,"nNowCnt":0,"nTabkeOutOdd":2,"nGameId":175,"nCapacity":6,"nTableIndex":2,
			  "isIPLimit":false,"nSittedList":{},"isAOF":false,"nZhuaTou":0,"isGameing":0,"nPreAnte":2,"nStartAtLeast":2,
			  "isOnlyPlayByIOS":false,"nGoldType":1,"isGPSLimit":false,"sTableId":"565#53A7C12344","nOpentime":1767090008,"nBuyMax":50,
			  "nBigBlind":0,"nIsPerson":0,"nInsureMode":1,"nUseTime":0,"isDPreAnte":true,"nLiveUserID":0,"preAnteOdd":10,"nBuyMin":20,
			  "isForceBlind":false,"nKeepTime":1800,"nClubId":17,"nTableStatus":1}`,
			`{"sTableName":"amF5MDAyLTAxLTIyNTM=","nSmallBlind":2,"nTabkeOutOdd":2,"nGameId":125,"nNowCnt":0,"nCapacity":6,
			  "isIPLimit":false,"nSittedList":{},"nTableIndex":1,"nZhuaTou":8,"isGameing":0,"isGPSLimit":false,"nPreAnte":0,
			  "isOnlyPlayByIOS":false,"nGoldType":1,"isAOF":false,"sTableId":"572#53A7C12343","nOpentime":1767090008,"nStartAtLeast":2,
			  "nBuyMax":800,"nUseTime":0,"nInsureMode":1,"nIsPerson":0,"nBigBlind":4,"nLiveUserID":0,"preAnteOdd":2,"nBuyMin":80,
			  "isForceBlind":true,"nKeepTime":1800,"nClubId":17,"nTableStatus":1}`,
		},
	}

	agent.WriteMsg(response_clubs_get_table_list) // 给发送者回应一个消息

	log.Debug("My: handle_request_clubs_get_table_list 已响应")
}

func get_my_sql_user_data(wait_group *sync.WaitGroup) {
	defer wait_group.Done()

	if !my_sql_gorm.Migrator().HasTable(&models.AccountsInfo{}) { // 检查表是否存在，不存在则迁移
		my_sql_gorm.AutoMigrate(&models.AccountsInfo{})
		log.Debug("My: 已成功创建数据表")
	} else {
		log.Debug("My: 数据表已存在")
	}

	var count int64
	my_sql_gorm.Model(&models.AccountsInfo{}).Where("Accounts = ?", "awu1001").Count(&count)

	if count == 0 { // 检查用户是否存在，不存在则创建
		accounts_info := models.AccountsInfo{Accounts: "awu1001"}
		result_create := my_sql_gorm.Create(&accounts_info)

		if result_create.Error != nil {
			log.Debug("My: 创建用户错误 => ", result_create.Error)
		} else {
			log.Debug("My: 已成功创建用户，用户 ID => %d\n", accounts_info.UserID)
		}
	} else {
		log.Debug("My: 用户已存在")
	}

	var accounts_info models.AccountsInfo
	my_sql_gorm.First(&accounts_info, "Accounts = ?", "awu1001") // 根据账号名查询用户
	// log.Debug("My: 查询到用户 => %+v\n", accounts_info)
}

func get_redis_user_data(wait_group *sync.WaitGroup) {
	defer wait_group.Done()

	hashKey := "PublicUserInfo_14000038" // 哈希键
	log.Debug("My: Redis 哈希键 => %s\n", hashKey)

	context_with_timeout, cancel := context.WithTimeout(context.Background(), 3*time.Second) // 每次操作都创建 3 秒超时的 context
	defer cancel()                                                                           // 调用 cancel 以释放资源

	fields, error_get := redis_client.HKeys(context_with_timeout, hashKey).Result() // 获取所有字段名

	if error_get != nil {
		log.Debug("My: 获取 Redis 所有字段名 => %v", error_get)
	} else {
		log.Debug("My: 已成功获取 Redis 所有字段名")
	}

	for _, field := range fields { // 遍历并获取每个字段的值
		value, error_get := redis_client.HGet(context_with_timeout, hashKey, field).Result()

		if error_get != nil {
			log.Debug("My: Redis 字段 %s ，获取值错误 => %v", field, error_get)
		}

		// log.Debug("My: Field => %s, Value => %s\n", field, value)

		if "sNickName" == field {
			nick_name = value
		}

		if "nUserID" == field {
			var ptr *int32

			if num, err := strconv.ParseInt(value, 10, 32); err == nil {
				ptr = new(int32)
				*ptr = int32(num)
			}

			user_id = ptr
		}
	}
}

func int32_to_pointer_int32(v int32) *int32         { return &v } // 辅助函数，简化指针创建
func float64_to_pointer_float64(v float64) *float64 { return &v } // 辅助函数，简化指针创建

func string_to_pointer_string(s string) *string { // 辅助函数，将 string 转换为 *string
	return &s
}
