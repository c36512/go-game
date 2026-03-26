package logics

import (
	"github.com/name5566/leaf/gate"
	"github.com/name5566/leaf/log"

	"google.golang.org/protobuf/proto"

	"server/msg"
	"server/utilities/redis_data"
)

func HandleRequestClubChatAppKey(args []interface{}) {
	message := args[0].(*msg.ClubChatAppKeyReq)    // 收到的消息
	agent := args[1].(gate.Agent)    // 消息的发送者

	log.Debug("My: handle_request_club_chat_app_key 收到 message => %v", message)    // 输出收到的消息内容

	// TODO : 检测用户是否注册IM 
	
	appKey := redis_data.GetPayDomainName("appKey")

	// "a4e8f856c04e77d2261cdd540e561c40"
	agent.WriteMsg(&msg.ClubChatAppKeyRsp{    // 给发送者回应一个消息
		SAppKey: proto.String(appKey),
	})

	log.Debug("My: handle_request_club_chat_app_key 已响应")
}
