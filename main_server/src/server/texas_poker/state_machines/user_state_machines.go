package state_machines

import "github.com/looplab/fsm"

type UserState string

const (        // 定义状态枚举
    StateUserLogout UserState = "STATE_LOGOUT"
    StateUserLogin  UserState = "STATE_LOGIN"
)

type UserEvent string

const (    // 定义事件枚举
    EventUserLogin  UserEvent = "EVENT_LOGIN"
    EventUserLogout UserEvent = "EVENT_LOGOUT"
)

type StateMachineUser struct {    // 用户状态机结构体
	Name string
	FSM  *fsm.FSM
}