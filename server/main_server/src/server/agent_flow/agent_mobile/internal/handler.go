package internal

import (
	"fmt"
	l "log"
	"reflect"
	"server/agent_flow/agent_mobile/core"
	"server/agent_flow/agent_mobile/global"
	"server/agent_flow/agent_mobile/server"
	"server/msg"

	"github.com/name5566/leaf/log"
	// "encoding/json"

	"github.com/hashicorp/consul/api"
)

var client_consul *api.Client
var error_consul error
var registration_id = "" // Consul 注册服务的 ID

func init() {
	//初始化配置信息
	global.VP = core.Viper() // 初始化Viper
	fmt.Println("agent_mobile 初始化Viper完成")
	//初始化日志
	logger, err := log.New(global.CONFIG.Log.Level, "", l.LstdFlags) // 日志的级别，debug 、release 、error 、fatal
	if err != nil {
		return
	}
	global.LOG = logger
	//===========日志初始化完成===========
	//连接数据库
	InitDB()
	//注册Server
	RegisterServer()
	fmt.Println("agent_mobile 注册Server完成")
	//启动服务发现
	RegisterToConsul()
}

func RegisterServer() {
	handler(&msg.AgentInfoReq{}, server.AgentInfo)               // 获取代理信息的请求
	handler(&msg.AgentLevelListReq{}, server.AgentLevelList)     // 获取代理信息的请求
	handler(&msg.RebateLevelReq{}, server.GetRebateConfigByUser) // 获取佣金配置信息请求
	handler(&msg.AgentStatsReq{}, server.AgentStats)             // 代理统计列表
}
func handler(m interface{}, h interface{}) {
	skeleton.RegisterChanRPC(reflect.TypeOf(m), h)
}
