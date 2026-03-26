package utilities

import (
	"sync"

	"github.com/name5566/leaf/log"
	"github.com/name5566/leaf/gate"
)

type users_manager struct {
	sync.RWMutex
	users map[string]gate.Agent    // key 为 user_id，value 为用户 Agent
}

var (
	instance *users_manager
	once sync.Once
)

func SingletonUsersManager() *users_manager {    // SingletonUsersManager 获取 users_manager 单例
	once.Do(func() {
		instance = &users_manager{
			users: make(map[string]gate.Agent),
		}
	})

	return instance
}

func (users *users_manager) BindUser(user_id string, agent_new gate.Agent) {    // 绑定用户，如果用户已在线，则踢掉旧连接
	users.Lock()
	defer users.Unlock()

	if agent_old, ok := users.users[user_id]; ok {    // 检查是否存在旧连接 (顶号逻辑)
		log.Debug("My: 账号 %v 在别处登录，关闭旧连接", user_id)
		
		// agent_old.WriteMsg( &msg.S2C_KickOut{Reason: "Logged in elsewhere"} )    // 在 Close 前给旧 Agent 发送一个被顶号的消息

		agent_old.Close()
	}

	users.users[user_id] = agent_new    // 更新映射关系
	log.Debug("My: 账号 %v 已绑定 Agent", user_id)
}

func (users *users_manager) UnbindUser(user_id string) {    // 解绑用户 (通常在连接断开 OnClose 时调用)
	users.Lock()
	defer users.Unlock()

	delete(users.users, user_id)
	log.Debug("My: 账号 %v 已下线，清理数据", user_id)
}

func (users *users_manager) GetAgent(user_id string) gate.Agent {    // 获取用户的 Agent
	users.RLock()
	defer users.RUnlock()

	return users.users[user_id]
}