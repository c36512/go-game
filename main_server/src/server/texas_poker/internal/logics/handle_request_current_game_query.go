package logics

import (
	"github.com/name5566/leaf/gate"
	"github.com/name5566/leaf/log"

	"google.golang.org/protobuf/proto"

	"server/msg"
)

func HandleRequestCurrentGameQuery(args []interface{}) {
	message := args[0].(*msg.CurrentGameQuerryReq)    // 收到的消息
	agent := args[1].(gate.Agent)    // 消息的发送者

	log.Debug("My: HandleRequestCurrentGameQuery 收到 message => %v", message)    // 输出收到的消息内容

	agent.WriteMsg(&msg.CurrentGameQuerryRsp{    // 给发送者回应一个消息
		NGameId: proto.Int32(-1),
	})

	log.Debug("My: HandleRequestCurrentGameQuery 已响应")
}