package internal

import (
	"server/agent_flow/agent_mq/global"
	"server/base"

	"github.com/name5566/leaf/module"
)

var (
	skeleton = base.NewSkeleton()
)

type Module struct {
	*module.Skeleton
}

func (m *Module) OnInit() {
	m.Skeleton = skeleton
}

func (m *Module) OnDestroy() {
	//	关闭mysql连接
	CloseMysql(global.DB)
	//	关闭队列连接
	CloseNats()
}
