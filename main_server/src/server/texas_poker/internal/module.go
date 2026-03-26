package internal

import (
	"time"

	"github.com/name5566/leaf/log"
	"github.com/name5566/leaf/module"
	"github.com/name5566/leaf/timer"

	"server/base"
	"server/texas_poker/managers"
)

var (
	skeleton = base.NewSkeleton()
	ChanRPC  = skeleton.ChanRPCServer
)

type Module struct {
	*module.Skeleton
}

func (m *Module) OnInit() {
	log.Debug("My: 模块已加载，texas_poker -> module -> OnInit()")

	m.Skeleton = skeleton

	cron_express, error_cron := timer.NewCronExpr("*/1 * * * * *")    // 解析表达式，每秒执行一次

	if nil != error_cron {
		log.Debug("My: error_cron => %v", error_cron)

		return
	}

	m.Skeleton.CronFunc(cron_express, func() {    // 定时器在模块的 goroutine 中执行，保证协程数据同步
		managers.TexasPokerUpdateSystem(EcsWorld)    // ECS 系统，TexasPokerPlayManager 房间定时器逻辑，模块初始化时创建 EcsWorld
	})

	log.Debug("My: TexasPokerUpdateSystem 计时器已开启")

    // schedule_timeout_check(m)    // AfterFunc 实现计时器
}

func (m *Module) OnDestroy() {

}

func schedule_timeout_check(m *Module) {    // AfterFunc 实现计时器
    m.Skeleton.AfterFunc(1 * time.Second, func() {
        managers.TexasPokerUpdateSystem(EcsWorld)
        schedule_timeout_check(m)    // 递归调用实现循环
    })
}