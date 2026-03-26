package internal

import (
	"context"
	"server/lobby/components"
	"server/lobby/internal/logics"
	"server/lobby/state_machines"
	"server/msg"
	"server/utilities"

	"github.com/mlange-42/ark/ecs"
	"github.com/name5566/leaf/gate"
	"github.com/name5566/leaf/log"

	"google.golang.org/protobuf/proto"
)

var agents = make(map[gate.Agent]struct{})

func init() {
	skeleton.RegisterChanRPC("NewAgent", rpcNewAgent)
	skeleton.RegisterChanRPC("CloseAgent", rpcCloseAgent)
}

func rpcNewAgent(args []interface{}) {
	log.Debug("My: 新用户加入")

	a := args[0].(gate.Agent)
	_ = a

	agents[a] = struct{}{}

	for a := range agents {
		log.Debug("My: 广播")

		a.WriteMsg(&msg.Test{
			Text: proto.String("欢迎新用户"),
		})
	}
}

func rpcCloseAgent(args []interface{}) {
	a := args[0].(gate.Agent)
	_ = a

	if nil != a.UserData() {
        user_session := a.UserData().(*logics.UserSession)    // 获取当前用户的专属 Session

		ecs_map_user_id := ecs.NewMap[components.EcsComponentUserId](user_session.MyEcsWorldUser)
		user_id := ecs_map_user_id.Get(user_session.MyEntityUser)    // Session 中获取实体和组件
        
        utilities.SingletonUsersManager().UnbindUser(user_id.UserId)    // 从单例中移除，允许账号再次登录

		error_fsm := user_session.MyStateMachineUser.FSM.Event( context.Background(), string(state_machines.EventUserLogout) )    // 触发退出事件

		if error_fsm != nil {
			log.Debug("My: error_fsm => ", error_fsm)
		}
    }

	delete(agents, a)

	log.Debug("My: 用户已退出")
}