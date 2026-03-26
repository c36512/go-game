package internal

import (
	l "log"
	"reflect"

	"github.com/name5566/leaf/gate"
	"github.com/name5566/leaf/log"

	"google.golang.org/protobuf/proto"

	"server/msg"
	"server/conf"
	"server/utilities"
	"server/lobby/managers"
	"server/lobby/internal/logics"
)

var (
	local_host = conf.Server.LocalHost    // 本机服务地址

	my_sql_gorm = utilities.SingletonMySQL()    // MySQL 全局客户端单例
	redis_client = utilities.SingletonRedis()    // Redis 全局客户端单例
	client_consul, error_consul = utilities.SingletonConsul()    // Consul 全局客户端单例
)

func init() {    // 初始化模块，定义接口
	// handler(&msg.Hello{}, handleHello)    // 向当前模块（game 模块）注册 Hello 消息的消息处理函数 handleHello

	log.Debug("My: 包已成功导入，lobby -> handler -> init()")

	handler(&msg.Test{}, handle_test)    // 接口，向当前模块（game 模块）注册消息处理函数
	handler(&msg.Demo{}, logics.HandleDemo)
	handler(&msg.HeartbeatRequest{}, handle_request_heartbeat)    // 接口，关联心跳包请求和处理函数
	handler(&msg.Ruq_Logon{}, logics.HandleRequesUserLogin)    // 接口，关联用户登录请求和处理函数
	handler(&msg.LogonReq{}, logics.HandleRequestLoginLobby)    // 接口，关联登录大厅请求和处理函数
	handler(&msg.ClubChatAppKeyReq{}, logics.HandleRequestClubChatAppKey)    // 接口，关联俱乐部聊天 APPkey 请求和处理函数
	handler(&msg.ClubSGetUserClubListReq{}, logics.HandleRequestClubsGetUserClubList)    // 接口，关联获取用户的俱乐部列表请求和处理函数
	handler(&msg.HelpInfoReq{}, logics.HandleRequestHelpInfo)    // 接口，关联帮助信息请求和处理函数
	handler(&msg.BeforeLoadScenceReq{}, logics.HandleRequestBeforeLoadScene)    // 接口，关联前端加载游戏场景前，预查询请求和处理函数
	handler(&msg.ClubSLogOnReq{}, logics.HandleRequestClubsLogin)    // 接口，关联俱乐部登陆请求和处理函数
	handler(&msg.ClubSUserRedDotReq{}, logics.HandleRequestClubsUserRedDot)    // 接口，关联用户红点数据请求和处理函数
	handler(&msg.ClubSUserInfoReq{}, logics.HandleRequestClubsUserInfo)    // 接口，关联用户个人信息请求和处理函数
	handler(&msg.ClubSGetClubConfigReq{}, logics.HandleRequestClubsGetClubConfig)    // 接口，关联获取俱乐部相关配置请求和处理函数
	handler(&msg.ClubSGetTableListReq{}, logics.HandleRequestClubsGetTableList)    // 接口，关联俱乐部牌桌列表请求和处理函数

	logger, error_log := log.New("release", "", l.LstdFlags)    // 日志的级别，debug 、release 、error 、fatal

	if error_log != nil {
		log.Debug("My: error_log => %v", error_log)
	}

	defer logger.Close()

	// log.Export(logger)    // 关闭调试日志

	utilities.AgentServiceRegister()    // 注册服务到 Consul

	managers.InitManagerData()    // 调用 managers 包，进行数据加载
}

func handler(m interface{}, h interface{}) {
	skeleton.RegisterChanRPC(reflect.TypeOf(m), h)
}

func handleHello(args []interface{}) {
	m := args[0].(*msg.Hello)    // 收到的消息
	a := args[1].(gate.Agent)    // 消息的发送者

	log.Debug("hello %v", m.Name)    // 输出收到的消息内容

	a.WriteMsg(&msg.Hello{    // 给发送者回应一个消息
		Name: "client",
	})
}

func handle_test(args []interface{}) {
	message := args[0].(*msg.Test)    // 收到的消息
	agent := args[1].(gate.Agent)    // 消息的发送者

	log.Debug("My: handle_test 收到 message.GetText() => %v", message.GetText())    // 输出收到的消息内容

	agent.WriteMsg(&msg.Test{    // 给发送者回应一个消息
		Text: proto.String("欢迎，" + message.GetText()),
	})

	log.Debug("My: handle_test 已响应")
}

func handle_request_heartbeat(args []interface{}) {
	// message := args[0].(*msg.HeartbeatRequest)    // 收到的消息
	agent := args[1].(gate.Agent)    // 消息的发送者

	// log.Debug("My: handle_request_heartbeat 收到 message => %v", message)    // 输出收到的消息内容

	agent.WriteMsg(&msg.HeartbeatResponse{})    // 给发送者回应一个消息

	// log.Debug("My: handle_request_heartbeat 已响应")
}