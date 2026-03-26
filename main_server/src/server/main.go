package main

import (
	"github.com/name5566/leaf"
	lconf "github.com/name5566/leaf/conf"
	"github.com/name5566/leaf/module"

	"server/conf"
	"server/gate"
	"server/http"
	"server/lobby"
	"server/texas_poker"
)

func main() {
	lconf.LogLevel = conf.Server.LogLevel    // 全局的配置
	lconf.LogPath = conf.Server.LogPath
	lconf.LogFlag = conf.LogFlag
	lconf.ProfilePath = conf.Server.ProfilePath

    modules := []module.Module{    // 定义核心模块切片
        gate.Module,
        lobby.Module,
    }

	if conf.Server.TexasPokerModuleIsRun {    // 根据配置决定是否运行 texas_poker 模块
        modules = append(modules, texas_poker.Module)
    }

    if conf.Server.HttpModuleIsRun {    // 根据配置决定是否运行 http 模块
        modules = append(modules, http.Module)
    }

    leaf.Run(modules...)    // 框架安装模块，将切片展开并运行，模块的 OnInit() 将会按照顺序运行
}