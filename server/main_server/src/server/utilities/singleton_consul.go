package utilities

import (
	"fmt"
	"net/http"
	"sync"

	"github.com/hashicorp/consul/api"
	"github.com/name5566/leaf/log"

	"server/conf"
)

var (
	client_consul *api.Client
	once_consul   sync.Once

	consul_service_name = conf.Server.ConsulServiceMainServer.ServiceName // Consul 注册服务的名称
	consul_service_port = conf.Server.ConsulServiceMainServer.ServicePort // Consul 注册服务的端口
	registration        *api.AgentServiceRegistration

	local_host = conf.Server.LocalHost // 本机服务地址

	error_consul error
)

func SingletonConsul() (*api.Client, error) { // Consul 全局客户端单例

	once_consul.Do(func() {
		config := api.DefaultConfig()
		config.Address = conf.Server.ConsulServiceMainServer.Address // 读取配置文件

		client_consul, error_consul = api.NewClient(config) // 创建客户端

		if error_consul != nil {
			log.Debug("My: 创建 Consul 客户端有错误，error_consul => ", error_consul) // Once 内部如果发生错误，下次调用仍不会再次执行

			return
		}

		log.Debug("My: 已成功创建 Consul 客户端")
	})

	return client_consul, error_consul
}

func AgentServiceRegister() { // 注册服务到 Consul
	registration = &api.AgentServiceRegistration{ // 定义服务注册信息
		ID:      fmt.Sprintf("%s", consul_service_name), // 实例唯一 ID
		Name:    consul_service_name,                    // 服务逻辑名称
		Address: local_host,                             // 本机服务地址
		Port:    consul_service_port,                    // 服务端口
		Tags:    []string{"v1.0", "golang"},

		Check: &api.AgentServiceCheck{ // 配置健康检查
			HTTP:                           fmt.Sprintf("http://%s:%d/health", local_host, consul_service_port),
			Interval:                       "10s", // 每 10 秒检查一次
			Timeout:                        "5s",  // 检查超时时间
			DeregisterCriticalServiceAfter: "1m",  // 注册后如果检查失败，多久自动注销（可选，防止僵尸节点）
		},
	}

	error_consul = client_consul.Agent().ServiceRegister(registration) // 注册服务到 Consul

	if error_consul != nil {
		log.Debug("My: Consul 服务注册错误 => %v", error_consul)
	} else {
		log.Debug("My: Consul 服务注册成功，consul_service_name => %s", consul_service_name)

		go func() { // 启动服务并监听健康检查接口
			http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				w.Write([]byte("ok"))
			})

			log.Debug("My: Consul 服务运行在 => %d", consul_service_port)

			if error_consul := http.ListenAndServe(fmt.Sprintf(":%d", consul_service_port), nil); error_consul != nil {
				log.Debug("My: error_consul => %v", error_consul)
			}
		}()
	}
}
