package msg

import (
	// "github.com/name5566/leaf/network/json"
	"github.com/name5566/leaf/network/protobuf"
)

// 使用默认的 JSON 消息处理器（默认还提供了 protobuf 消息处理器）
// var Processor = json.NewProcessor()

var Processor = protobuf.NewProcessorCustom()    // 使用 Protobuf 消息处理器（二选一，JSON 消息处理器或 Protobuf 消息处理器），自定义协议
// var Processor = protobuf.NewProcessor()    // 原版 Protobuf 消息处理器

func init() {
	// 这里我们注册了一个 JSON 消息 Hello
	// Processor.Register(&Hello{})

	// 这里我们注册了 Protobuf 消息
	// ..\..\server\libraries\leaf@v0.0.0-20221021105039-af71eb082cda\network\protobuf\protobuf.go 中 cmd_config 指令对，按注册顺序，ID 自增
	// &Test{} ID 0 => {1, 11}, &Demo{} ID 1 => {2, 21}, &HeartbeatRequest{} ID 2 => {0, 0}
	Processor.Register( &Test{}, 1, 11 )
	Processor.Register( &Demo{}, 2, 21 )
	Processor.Register( &HeartbeatRequest{}, 0, 0 )    // 心跳包请求
	Processor.Register( &HeartbeatResponse{}, 5, 0 )    // 心跳包响应
	Processor.Register( &Rup_Logon{}, 1, 100 )    // 用户登录响应，主指令 1, 次指令 100
	Processor.Register( &Ruq_Logon{}, 1, 100 )    // 用户登录请求，主指令 1, 次指令 100 ，注册相同的主指令和次指令，后注册的起作用
	Processor.Register( &LogonReq{}, 101, 1 )    // 登录大厅请求
	Processor.Register( &LogonRsp{}, 101, 2 )    // 登录大厅响应
	Processor.Register( &GameListNotify{}, 101, 3 )    // 游戏列表更新通知
	Processor.Register( &ClubChatAppKeyReq{}, 110, 12 )    // 俱乐部聊天 APPkey 请求
	Processor.Register( &ClubChatAppKeyRsp{}, 110, 13 )    // 俱乐部聊天 APPkey 响应
	Processor.Register( &ClubSGetUserClubListReq{}, 263, 70 )    // 获取玩家的俱乐部列表请求
	Processor.Register( &ClubSGetUserClubListResp{}, 263, 71 )    // 获取玩家的俱乐部列表返回
	Processor.Register( &HelpInfoReq{}, 101, 33 )    // 帮助信息请求
	Processor.Register( &HelpInfoRsp{}, 101, 34 )    // 帮助信息回复
	Processor.Register( &BeforeLoadScenceReq{}, 101, 22 )    // 前端加载游戏场景前，预查询请求
	Processor.Register( &BeforeLoadScenceRsp{}, 101, 23 )    // 前端加载游戏场景前，预查询回复
	Processor.Register( &ClubSLogOnReq{}, 263, 2 )    // 俱乐部登录请求
	Processor.Register( &ClubSLogOnResp{}, 263, 3 )    // 俱乐部登录回复
	Processor.Register( &ClubSUserRedDotReq{}, 263, 95 )    // 玩家红点数据请求
	Processor.Register( &ClubSUserRedDotResp{}, 263, 96 )    // 玩家红点信息返回
	Processor.Register( &ClubSUserInfoReq{}, 263, 56 )    // 玩家个人信息请求
	Processor.Register( &ClubSUserInfoResp{}, 263, 57 )    // 玩家个人信息返回
	Processor.Register( &ClubSGetClubConfigReq{}, 263, 101 )    // 获取俱乐部相关配置请求
	Processor.Register( &ClubSGetClubConfigResp{}, 263, 102 )    // 获取俱乐部相关配置返回
	Processor.Register( &ClubSGetTableListReq{}, 263, 84 )    // 俱乐部牌桌列表请求
	Processor.Register( &ClubSGetTableListResp{}, 263, 85 )    // 俱乐部牌桌列表返回

	Processor.Register( &CurrentGameQuerryReq{}, 1, 29 )    // 查询玩家当前正在玩的游戏请求
	Processor.Register( &CurrentGameQuerryRsp{}, 1, 30 )    // 查询玩家当前正在玩的游戏返回
	Processor.Register( &ClubDeZhouLogOnReq{}, 231, 2 )    // 德州扑克登录请求
	Processor.Register( &ClubDeZhouLogOnRsp{}, 231, 3 )    // 德州扑克登录回复
	Processor.Register( &ChatLogonReq{}, 110, 2 )    // 聊天登录请求
	Processor.Register( &ChatLogonReq{}, 110, 3 )    // 聊天登录返回
}

// 一个结构体定义了一个 JSON 消息的格式
// 消息名为 Hello
type Hello struct {
	Name string
}