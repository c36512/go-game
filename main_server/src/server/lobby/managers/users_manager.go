package managers

import (
	"sync"

	"github.com/name5566/leaf/gate"
	"github.com/name5566/leaf/log"
)

var UsersManager = &struct_users{}    // 用户管理器

type struct_users struct {    // 德州扑克玩法结构体
	sync.RWMutex    // 读写锁
	map_users_agents map[string]gate.Agent    // UserId 与 Agent 的映射
}

func (users *struct_users) NewUsers() {
	users.map_users_agents = make(map[string]gate.Agent)    // 初始化用户与 Agent 的映射

	log.Debug("My: 用户管理器，创建已成功")
}

func (users *struct_users) CreateUserAgent(user_id string, agent gate.Agent) {    // 创建用户与 Agent 的映射
	users.Lock()
	defer users.Unlock()

	users.map_users_agents[user_id] = agent

	log.Debug("My: 已成功创建用户与 Agent 的映射")
}

func (users *struct_users) DeleteUserAgent(user_id string, agent gate.Agent) {    // 删除用户与 Agent 的映射
	users.Lock()
	defer users.Unlock()

	delete(users.map_users_agents, user_id)

	log.Debug("My: 已成功删除用户与 Agent 的映射")
}