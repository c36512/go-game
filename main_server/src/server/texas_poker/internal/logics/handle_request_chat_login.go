package logics

import (
	"github.com/name5566/leaf/log"
	"github.com/name5566/leaf/gate"

	"google.golang.org/protobuf/proto"

	"server/msg"
)

func HandleRequestChatLogin(args []any) {
	message := args[0].(*msg.ChatLogonReq)    // 收到的消息
	agent := args[1].(gate.Agent)    // 消息的发送者

	log.Debug("My: HandleRequestChatLogin 收到 message => %v", message)    // 输出收到的消息内容

	agent.WriteMsg(&msg.ChatLogonRsp{    // 给发送者回应一个消息
		NRlt: proto.Int32(0),
		Accid: proto.String("123"),
		Token: proto.String("token"),
	})

	log.Debug("My: HandleRequestChatLogin 已响应")
}