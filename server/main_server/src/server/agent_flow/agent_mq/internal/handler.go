package internal

import (
	"fmt"
	l "log"
	"server/agent_flow/agent_mq/core"
	"server/agent_flow/agent_mq/global"
	"server/agent_flow/agent_mq/server"

	"github.com/name5566/leaf/log"
	// "encoding/json"
)

func init() {
	//初始化配置信息
	global.VP = core.Viper() // 初始化Viper
	fmt.Println("agent_mq 初始化Viper完成")
	//初始化日志
	logger, err := log.New("debug", "", l.LstdFlags) // 日志的级别，debug 、release 、error 、fatal
	if err != nil {
		panic(err)
		return
	}
	global.LOG = logger
	//===========日志初始化完成===========
	//连接数据库
	InitDB()
	//连接Nats
	InitNats()
	//注册SubServer
	RegisterSubscribeServer()
	fmt.Println("agent_mq 注册Server完成")
}

// RegisterSubscribeServer 消费订阅注册
func RegisterSubscribeServer() {
	//用户邀请
	go server.UserInviteSuccess()
}
