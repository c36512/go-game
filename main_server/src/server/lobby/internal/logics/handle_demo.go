package logics

import (
	"server/msg"

	"github.com/name5566/leaf/gate"
	"github.com/name5566/leaf/log"

	"google.golang.org/protobuf/proto"
)

func HandleDemo(args []interface{}) {
	message := args[0].(*msg.Demo)    // 收到的消息
	agent := args[1].(gate.Agent)    // 消息的发送者

	log.Debug("My: handle_demo 收到 message => %v", message)    // 输出收到的消息内容

	agent.WriteMsg(&msg.Demo{    // 给发送者回应一个消息
		DemoId: proto.Int32(11),
	})

	log.Debug("My: handle_demo 已响应")
}