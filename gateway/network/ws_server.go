package network

import (
	"net/http"

	"github.com/gorilla/websocket"
	"github.com/liangdas/mqantserver/internal/logger"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func ServeWS(w http.ResponseWriter, r *http.Request) {
	ip := r.RemoteAddr
	/* 暂时不用，用外部WAF
	if !AllowIP(ip) {
		logger.Infof("ipLimiter: Deny ip=%v", ip)
		return
	}
	*/
	logger.Infof("New Client:%v", ip)

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	s := NewSession(conn)
	SessionMgr.Add(s)

	go s.readLoop()
	go s.dispatchLoop()
	go s.writeLoop()
}
