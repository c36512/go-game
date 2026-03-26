package router

import (
	"github.com/liangdas/mqantserver/internal/handler"
	"github.com/liangdas/mqantserver/internal/logger"
	"github.com/spf13/viper"
)

type BackendInfo struct {
	Name string
	Addr string
}

var ServerMgr *BackendServerMgr

type BackendServerMgr struct {
	backendServerMsgHandler *handler.MsgHandlerMgr
	backendServer           map[string]*BackendSession
}

func NewBackendServerMgr() *BackendServerMgr {
	mgr := &BackendServerMgr{
		backendServerMsgHandler: handler.NewMsgHandlerMgr(),
		backendServer:           make(map[string]*BackendSession),
	}

	var servers []BackendInfo
	if err := viper.UnmarshalKey("backends", &servers); err != nil {
		panic(err)
	}

	for _, v := range servers {
		conn := NewLogicConn(v.Name, v.Addr)
		conn.Connect()
		mgr.backendServer[v.Name] = conn
	}

	initBackendMsgHandler(mgr)
	return mgr
}

func InitBackends() {
	ServerMgr = NewBackendServerMgr()
}

func (mgr *BackendServerMgr) SendToBackend(name string, uid int64, pkt *handler.NetPacket) {
	bs, ok := mgr.backendServer[name]
	if !ok {
		logger.Errorf("BackendServer %v Not Exist!", name)
		return
	}

	bs.SendToUser(uid, pkt.MainCmd, pkt.SubCmd, pkt.Body)
}
