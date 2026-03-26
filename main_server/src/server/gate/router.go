package gate

import (
	"server/msg"
	"server/lobby"
	"server/texas_poker"
)

func init() {
	// 这里指定消息 Hello 路由到 lobby 大厅模块
	// 模块间使用 ChanRPC 通讯，消息路由也不例外
	// msg.Processor.SetRouter(&msg.Hello{}, lobby.ChanRPC)

    msg.Processor.SetRouter(&msg.Test{}, lobby.ChanRPC)    // 这里指定消息路由到 lobby 大厅模块
	msg.Processor.SetRouter(&msg.Demo{}, lobby.ChanRPC)
	msg.Processor.SetRouter(&msg.HeartbeatRequest{}, lobby.ChanRPC)    // 心跳包请求
	msg.Processor.SetRouter(&msg.Ruq_Logon{}, lobby.ChanRPC)    // 用户登录请求
	msg.Processor.SetRouter(&msg.LogonReq{}, lobby.ChanRPC)    // 登录大厅请求
	msg.Processor.SetRouter(&msg.ClubChatAppKeyReq{}, lobby.ChanRPC)    // 俱乐部聊天 APPkey 请求
	msg.Processor.SetRouter(&msg.ClubSGetUserClubListReq{}, lobby.ChanRPC)    // 获取玩家的俱乐部列表请求
	msg.Processor.SetRouter(&msg.HelpInfoReq{}, lobby.ChanRPC)    // 帮助信息请求
	msg.Processor.SetRouter(&msg.BeforeLoadScenceReq{}, lobby.ChanRPC)    // 前端加载游戏场景前，预查询请求
	msg.Processor.SetRouter(&msg.ClubSLogOnReq{}, lobby.ChanRPC)    // 俱乐部登陆请求
	msg.Processor.SetRouter(&msg.ClubSUserRedDotReq{}, lobby.ChanRPC)    // 玩家红点数据请求
	msg.Processor.SetRouter(&msg.ClubSUserInfoReq{}, lobby.ChanRPC)    // 玩家个人信息请求
	msg.Processor.SetRouter(&msg.ClubSGetClubConfigReq{}, lobby.ChanRPC)    // 获取俱乐部相关配置请求
	msg.Processor.SetRouter(&msg.ClubSGetTableListReq{}, lobby.ChanRPC)    // 俱乐部牌桌列表请求

	msg.Processor.SetRouter(&msg.CurrentGameQuerryReq{}, texas_poker.ChanRPC)    // 查询玩家当前正在玩的游戏请求
	msg.Processor.SetRouter(&msg.ClubDeZhouLogOnReq{}, texas_poker.ChanRPC)    // 德州扑克登录请求
	msg.Processor.SetRouter(&msg.ChatLogonReq{}, texas_poker.ChanRPC)    // 聊天登录请求
}