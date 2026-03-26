package internal

import (
	"reflect"
	
	"github.com/name5566/leaf/log"

	"server/conf"
)

func handleMsg(m interface{}, h interface{}) {
	skeleton.RegisterChanRPC(reflect.TypeOf(m), h)
}

func init() {
	if false == conf.Server.HttpModuleIsRun {    // 根据配置决定是否运行 http 模块
		
		return
	}

	go func() {
			log.Debug("My: 包已成功导入，http -> handler -> init()")
		}()

		go Index()    // 启动 HTTP 服务
}