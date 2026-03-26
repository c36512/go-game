package logics

import (
	"server/lobby/components"
	"server/lobby/managers"
	"server/msg"
	"strconv"

	"github.com/mlange-42/ark/ecs"
	"github.com/name5566/leaf/gate"
	"github.com/name5566/leaf/log"

	"google.golang.org/protobuf/proto"
)

func HandleRequestClubsUserRedDot(args []interface{}) {
	_ = args[0].(*msg.ClubSUserRedDotReq) // 红点请求包无有效参数
	agent := args[1].(gate.Agent)

	userSession, _ := agent.UserData().(*UserSession)

	userInfo := ecs.NewMap[components.EcsComponentUserInfo](userSession.MyEcsWorldUser).Get(userSession.MyEntityUser)
	userId, err := strconv.Atoi(userInfo.UserId)

	redDots, err := managers.GetClubUserRedDot(userId)
	if err != nil {
		log.Error("My: HandleRequestClubsUserRedDot query failed userId=%d err=%v", userId, err)
		agent.WriteMsg(&msg.ClubSUserRedDotResp{ArrRedot: make([]*msg.ClubSRedotData, 0)})
		return
	}

	arrRedot := make([]*msg.ClubSRedotData, 0, len(redDots))
	for _, dot := range redDots {
		if dot.Type <= 0 {
			continue
		}
		arrRedot = append(arrRedot, &msg.ClubSRedotData{
			NType:  proto.Int32(int32(dot.Type)),
			NCount: proto.Int32(int32(dot.Count)),
		})
	}

	agent.WriteMsg(&msg.ClubSUserRedDotResp{
		ArrRedot: arrRedot,
	})

	log.Debug("My: HandleRequestClubsUserRedDot userId=%d arrRedot=%d", userId, len(arrRedot))
}
