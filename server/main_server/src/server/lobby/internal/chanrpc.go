package internal

import (
	"context"
	"server/lobby/internal/logics"
	"server/lobby/state_machines"
	"server/msg"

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

	delete(agents, a)

	error_fsm := logics.StateMachineUser.FSM.Event(context.Background(), string(state_machines.EventUserLogout)) // 触发退出事件

	if error_fsm != nil {
		log.Debug("My: error_fsm => ", error_fsm)
	}

	log.Debug("My: 用户已退出")
}
