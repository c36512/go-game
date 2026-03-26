package main

import (
	"server/agent_flow/agent_mobile"
	"server/agent_flow/agent_scheduler"
	"server/conf"
	"server/gate"
	"server/lobby"
	"server/texas_poker"

	"github.com/name5566/leaf"
	lconf "github.com/name5566/leaf/conf"
	// "server/http"
)

func main() {
	lconf.LogLevel = conf.Server.LogLevel
	lconf.LogPath = conf.Server.LogPath
	lconf.LogFlag = conf.LogFlag
	lconf.ConsolePort = conf.Server.ConsolePort
	lconf.ProfilePath = conf.Server.ProfilePath

	leaf.Run(
		gate.Module,
		lobby.Module,
		texas_poker.Module,
		// http.Module,
		//代理的移动端(C端)
		agent_mobile.Module,
		//	代理的队列消费者端
		//agent_mq.Module,
		agent_scheduler.Module,
	)
}
