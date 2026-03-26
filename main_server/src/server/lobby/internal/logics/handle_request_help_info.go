package logics

import (
	"server/lobby/components"
	"server/msg"
	"server/utilities/redis_data"

	"github.com/mlange-42/ark/ecs"
	"github.com/name5566/leaf/gate"
	"github.com/name5566/leaf/log"

	"google.golang.org/protobuf/proto"
)

func HandleRequestHelpInfo(args []interface{}) {
	message := args[0].(*msg.HelpInfoReq)    // 收到的消息
	agent := args[1].(gate.Agent)    // 消息的发送者

	user_session := agent.UserData().(*UserSession)    // 获取当前用户的专属 Session

	group_id := ecs.NewMap[components.EcsComponentUserInfo](user_session.MyEcsWorldUser).Get(user_session.MyEntityUser).GroupId

	user_id := message.GetNUserID()
	game_id := message.GetNGameID()


	ui_type, err := redis_data.GetHelpUI(group_id)
	if err != nil {
		log.Debug("My: handle_request_help_info GetHelpUI Error: %v", err)
		return
	}

	log.Debug("My: handle_request_help_info 收到 message => %v", message)    // 输出收到的消息内容

	agent.WriteMsg(&msg.HelpInfoRsp{
		SUiType:     proto.String(ui_type),
		NInfoDetail: proto.String(""),
	})    // 给发送者回应一个消息

	log.Debug("My: handle_request_help_info 已响应 game_id => %v user_id=> %v", game_id, user_id)
}