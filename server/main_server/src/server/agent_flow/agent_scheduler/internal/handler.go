package internal

import (
	"fmt"
	l "log"
	"server/agent_flow/agent_scheduler/core"
	"server/agent_flow/agent_scheduler/global"
	"server/agent_flow/agent_scheduler/server"

	"github.com/name5566/leaf/log"
	"github.com/robfig/cron/v3"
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
	fmt.Println("agent_scheduler 注册Server完成")
	go func() {
		c := cron.New(cron.WithSeconds())

		// 每 10 秒更新一次
		c.AddFunc("0 */1 * * * *", server.CalculateCommission)
		go server.CalculateCommission()
		c.Start()
	}()
}
