package logics

import (
	"server/msg"

	"github.com/name5566/leaf/gate"
	"github.com/name5566/leaf/log"

	"google.golang.org/protobuf/proto"
)

func HandleRequestClubsGetClubConfig(args []interface{}) {
	message := args[0].(*msg.ClubSGetClubConfigReq)    // 收到的消息
	agent := args[1].(gate.Agent)    // 消息的发送者

	log.Debug("My: handle_request_clubs_get_club_config 收到 message => %v", message)    // 输出收到的消息内容

	agent.WriteMsg(&msg.ClubSGetClubConfigResp{    // 给发送者回应一个消息
		SClubConfig: proto.String(""),
	})

	log.Debug("My: handle_request_clubs_get_club_config 已响应")
}