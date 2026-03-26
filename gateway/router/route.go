package router

import (
	"github.com/liangdas/mqantserver/gateway/network"
	"github.com/liangdas/mqantserver/internal/handler"
	"github.com/liangdas/mqantserver/protocol/pb"
)

var dontNeedLoginCmdKey = map[uint32]struct{}{
	key(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_JOIN_REQ)): struct{}{},
}

type HandlerFunc func(*network.ClientSession, *handler.NetPacket)

var handlers = map[uint32]HandlerFunc{}

func key(m, s uint16) uint32 {
	return uint32(m)<<16 | uint32(s)
}

func Register(m, s uint16, h HandlerFunc) {
	handlers[key(m, s)] = h
}

func Dispatch(sess *network.ClientSession, pkt *handler.NetPacket) {
	if h, ok := handlers[key(pkt.MainCmd, pkt.SubCmd)]; ok {
		h(sess, pkt)
		return
	}

	sess.Close()
}

func RequireLogin(s *network.ClientSession, mainCmd uint16, subCmd uint16) bool {
	if _, ok := dontNeedLoginCmdKey[key(mainCmd, subCmd)]; ok {
		return true
	}

	return s.UserID != 0
}
