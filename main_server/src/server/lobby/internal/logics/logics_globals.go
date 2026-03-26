package logics

import (
	"context"

	"github.com/looplab/fsm"
	"github.com/mlange-42/ark/ecs"    // 实体组件系统 ECS 库
	"github.com/name5566/leaf/log"

	"server/lobby/state_machines"
)

type UserSession struct {
    MyStateMachineUser *state_machines.StateMachineUser    // 用户状态机
    MyEcsWorldUser *ecs.World    // 用户 ECS 世界对象
    MyEntityUser ecs.Entity    // 用户 ECS 世界中的实体
}

type StateMachinesStateMachineUser struct {    // 內嵌（Embedding）状态机结构体
    *state_machines.StateMachineUser
}

func NewStateMachineUser(name string) *state_machines.StateMachineUser {    // 新建用户状态机
    TheStateMachineUser := &state_machines.StateMachineUser{
        Name: name,
    }

    TheStateMachineUser.FSM = fsm.NewFSM(
        string(state_machines.StateUserLogout),

        fsm.Events{
            {
				Name: string(state_machines.EventUserLogin), 
			    Src: []string{string(state_machines.StateUserLogout)}, 
			    Dst: string(state_machines.StateUserLogin) },    // 登录状态转换事件
            {
				Name: string(state_machines.EventUserLogout), 
			    Src: []string{string(state_machines.StateUserLogin)}, 
			    Dst: string(state_machines.StateUserLogout) },    // 退出状态转换事件
        },
		
        fsm.Callbacks{
            "enter_state": func(_ context.Context, e *fsm.Event) {    // 进入状态事件的回调
				StateMachinesStateMachineUser{TheStateMachineUser}.EnterState(e) 
			},
        },
    )

    return TheStateMachineUser
}

func (TheStateMachineUser StateMachinesStateMachineUser) EnterState(e *fsm.Event) {    // 进入状态事件的回调函数，处理状态机业务逻辑
    log.Debug("My: %s => %s", TheStateMachineUser.Name, e.Dst)

	switch e.Dst {

    case string(state_machines.StateUserLogin):    // 处理登录事件的状态
	    log.Debug("My: state_machines.StateUserLogin => %s", state_machines.StateUserLogin)
		
		if len(e.Args) > 0 {    // 处理传递过来的参数
			if args, ok := e.Args[0].([]interface{}); ok {
				DoUserLogin(args)    // 登录的逻辑
			} else {
				log.Error("My: EnterState Login args type assertion failed")
			}
		} else {
			log.Error("My: EnterState Login missing args")
		}

    case string(state_machines.StateUserLogout):
		log.Debug("My: state_machines.StateUserLogout => %s", state_machines.StateUserLogout)

    }
}