package logics

import (
	"context"

	"github.com/looplab/fsm"
	"github.com/mlange-42/ark/ecs"
	"github.com/name5566/leaf/log"

	"server/lobby/state_machines"
)

var ( // 业务逻辑的全局变量
	MyArgs []interface{} // 接收的参数列表

	StateMachineUser *state_machines.StateMachineUser // 用户状态机
	EcsWorld         *ecs.World                       // ECS 世界对象
)

type StateMachinesStateMachineUser struct { // 內嵌（Embedding）状态机结构体
	*state_machines.StateMachineUser
}

func NewStateMachineUser(name string) *state_machines.StateMachineUser { // 新建用户状态机
	TheStateMachineUser := &state_machines.StateMachineUser{
		Name: name,
	}

	TheStateMachineUser.FSM = fsm.NewFSM(
		string(state_machines.StateUserLogout),

		fsm.Events{
			{
				Name: string(state_machines.EventUserLogin),
				Src:  []string{string(state_machines.StateUserLogout)},
				Dst:  string(state_machines.StateUserLogin)}, // 登录状态转换事件
			{
				Name: string(state_machines.EventUserLogout),
				Src:  []string{string(state_machines.StateUserLogin)},
				Dst:  string(state_machines.StateUserLogout)}, // 退出状态转换事件
		},

		fsm.Callbacks{
			"enter_state": func(_ context.Context, e *fsm.Event) { // 进入状态事件的回调
				StateMachinesStateMachineUser{TheStateMachineUser}.EnterState(e)
			},
		},
	)

	return TheStateMachineUser
}

func (TheStateMachineUser StateMachinesStateMachineUser) EnterState(e *fsm.Event) { // 进入状态事件的回调函数，处理状态机业务逻辑
	log.Debug("My: %s => %s", TheStateMachineUser.Name, e.Dst)

	switch e.Dst {

	case string(state_machines.StateUserLogin): // 处理登录事件的状态
		log.Debug("My: state_machines.StateUserLogin => %s", state_machines.StateUserLogin)
		DoUserLogin()

	case string(state_machines.StateUserLogout):
		log.Debug("My: state_machines.StateUserLogout => %s", state_machines.StateUserLogout)

	}
}
