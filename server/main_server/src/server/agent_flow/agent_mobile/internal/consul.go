package internal

import (
	"fmt"
	"net/http"
	global2 "server/agent_flow/agent_mobile/global"

	"github.com/hashicorp/consul/api"
	"github.com/name5566/leaf/log"
)

func RegisterToConsul() {
	ServicePort := global2.CONFIG.ConsulServiceMainServerAgent.ServicePort
	ServiceName := global2.CONFIG.ConsulServiceMainServerAgent.ServiceName
	ConsulAddr := global2.CONFIG.ConsulServiceMainServerAgent.ConsulAddr
	localIp := global2.CONFIG.ConsulServiceMainServerAgent.LocalIp
	go func() { // 启动服务并监听健康检查接口
		http.HandleFunc("/agentHealth", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("ok"))
		})

		log.Debug("My: Consul 服务运行在 => %d", ServicePort)

		if error_consul := http.ListenAndServe(fmt.Sprintf(":%d", ServicePort), nil); error_consul != nil {
			log.Debug("My: error_consul => %v", error_consul)
		}
	}()
	config := api.DefaultConfig() // 创建 Consul 客户端
	config.Address = ConsulAddr
	client_consul, error_consul = api.NewClient(config)

	if error_consul != nil {
		log.Debug("My: Consul 客户端创建错误 => ", error_consul)
	}

	registration := &api.AgentServiceRegistration{ // 定义服务注册信息
		ID:      fmt.Sprintf("%s@abc123abc123aacc", ServiceName), // 实例唯一 ID
		Name:    ServiceName,                                     // 服务逻辑名称
		Address: localIp,                                         // 本机服务地址
		Port:    ServicePort,                                     // 服务端口
		Tags:    []string{"v1.0", "golang"},
		Check: &api.AgentServiceCheck{ // 配置健康检查
			HTTP:                           fmt.Sprintf("http://%s:%d/agentHealth", localIp, ServicePort),
			Interval:                       "10s", // 每 10 秒检查一次
			Timeout:                        "5s",  // 检查超时时间
			DeregisterCriticalServiceAfter: "1m",  // 注册后如果检查失败，多久自动注销（可选，防止僵尸节点）
		},
	}

	error_consul = client_consul.Agent().ServiceRegister(registration) // 注册服务到 Consul

	if error_consul != nil {
		log.Debug("My: Consul 服务注册错误 => %v", error_consul)
	}

	registration_id = registration.ID
	log.Debug("My: Consul 服务注册成功 registration_id => %s", registration_id)
}
