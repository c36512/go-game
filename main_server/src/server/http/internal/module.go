package internal

import (
	"github.com/name5566/leaf/log"
	"github.com/name5566/leaf/module"

	"server/base"
)

var (
	skeleton = base.NewSkeleton()
	ChanRPC  = skeleton.ChanRPCServer
)

type Module struct {
	*module.Skeleton
}

func (m *Module) OnInit() {
	log.Debug("My: 模块已加载，http -> module -> OnInit()")

	m.Skeleton = skeleton
}

func (m *Module) OnDestroy() {

}
