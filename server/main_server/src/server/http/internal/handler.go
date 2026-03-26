package internal

import (
	"reflect"
	"github.com/name5566/leaf/log"
)

func handleMsg(m interface{}, h interface{}) {
	skeleton.RegisterChanRPC(reflect.TypeOf(m), h)
}

func init() {
	go func() {
		log.Debug("My: http -> handler -> init()")
	}()

	go Index()    // 启动 HTTP 服务
}