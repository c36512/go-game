package internal

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/name5566/leaf/log"
	"github.com/name5566/leaf/module"

	"server/base"
	"server/conf"
)

var (
	skeleton = base.NewSkeleton()
	ChanRPC  = skeleton.ChanRPCServer

	consul_service_name = conf.Server.ConsulServiceMainServer.ServiceName    // Consul 注册服务的名称
)

type Module struct {
	*module.Skeleton
}

func (m *Module) OnInit() {
	log.Debug("My: 模块已加载，lobby -> module -> OnInit()")

	m.Skeleton = skeleton
}

func (m *Module) OnDestroy() {
    log.Debug("My: lobby -> module -> OnDestroy()")
    log.Debug("My: consul_service_name => " + consul_service_name)

	quit := make(chan os.Signal, 1)    // 监听退出信号，实现优雅注销
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Debug("My: 正在注销并关闭 Consul 服务")

	var error_consul = client_consul.Agent().ServiceDeregister(consul_service_name)

	if error_consul != nil {
		log.Debug("My: 注销并关闭 Consul 服务有错误 => %v", error_consul)
	} else {
		log.Debug("My: 服务已成功从 Consul 注销并关闭")
	}
}