package logics

import (
	"server/msg"

	"github.com/name5566/leaf/gate"
	"github.com/name5566/leaf/log"

	"google.golang.org/protobuf/proto"
)

func HandleRequestClubsUserInfo(args []interface{}) {
	message := args[0].(*msg.ClubSUserInfoReq)    // 收到的消息
	agent := args[1].(gate.Agent)    // 消息的发送者

	log.Debug("My: handle_request_clubs_user_info 收到 message => %v", message)    // 输出收到的消息内容

	resonse_clubs_user_info := &msg.ClubSUserInfoResp{
		NRlt:    proto.Int32(0),
		SErrStr: proto.String("success"),
		TUserInfo: &msg.ClubSUserInfo{
			NUserId:          proto.Int32(14000038),
			SFaceId:          proto.String("1"),
			SName:            proto.String("VklQMDM4ODIyMg=="),    // Base64编码的昵称
			NSex:             proto.Int32(0),
			NGold:            proto.Float64(200000),
			STime:            proto.String("2025-12-23 16:18:59"),
			SPhone:           proto.String(""),
			NAllCount:        proto.Int32(0),
			NMaxProfit:       proto.Float64(0),
			SPersonality:     proto.String(""),
			NHandCount:       proto.Int32(0),
			NMaxHandProfit:   proto.Float64(0),
			NVip:             proto.Int32(0),
			NExp:             proto.Int32(0),
			NGloryLevel:      proto.Int32(0),
			NLevelStart:      proto.Int32(0),
			NOpenProtection:  proto.Int32(0),
			NWithDrawGold:    proto.Float64(0),
			NNotWithDrawGold: proto.Float64(200000),
			NReviewedGold:    proto.Int32(0),
			NExchangeRate:    proto.Float64(1),
			NTransSwitch:     proto.Int32(0),
			SMail:            proto.String(""),
			NFreeCount:       proto.Int32(1),
			NPrice:           proto.Float64(0),
		},
	}

	agent.WriteMsg(resonse_clubs_user_info)    // 给发送者回应一个消息

	log.Debug("My: handle_request_clubs_user_info 已响应")
}