package server

import (
	"fmt"
	"server/agent_flow/agent_mq/global"

	"github.com/nats-io/nats.go"
)

func UserInviteSuccess() {
	sub, err := global.JsCtx.Subscribe(global.TopicUserInviteSuccess, func(msg *nats.Msg) {
		// 4️⃣ 消费消息
		fmt.Println("收到消息:", string(msg.Data))
		err := msg.Ack()
		if err != nil {
			global.LOG.Error("ack err:", err.Error())
			return
		}
	}, nats.Durable(global.ConsumerReward))
	if err != nil {
		global.LOG.Error("user invite success err:", err.Error())
		return
	}
	defer sub.Unsubscribe()
	select {}
}
