package internal

import (
	"server/agent_flow/agent_mq/global"

	"github.com/nats-io/nats.go"
)

var nc *nats.Conn

func InitNats() {
	// 连接 NATS
	ncT, err := nats.Connect(nats.DefaultURL, nats.UserInfo("app", "123456")) // 默认 nats://127.0.0.1:4222
	if err != nil {
		panic(err)
	}
	nc = ncT
	// 2️⃣ 获取 JetStream 上下文
	js, err := nc.JetStream()
	if err != nil {
		panic(err)
	}
	global.JsCtx = js
}
func CloseNats() {
	nc.Close()
}
