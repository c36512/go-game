package network

import (
	"github.com/liangdas/mqantserver/internal/handler"
	"github.com/liangdas/mqantserver/protocol/pb"
)

type HandlerFunc func(handler.Session, *pb.Packet)

var handlers = map[uint32]HandlerFunc{}

func key(m, s uint16) uint32 {
	return uint32(m)<<16 | uint32(s)
}

func Register(m, s uint16, h HandlerFunc) {
	handlers[key(m, s)] = h
}

func Dispatch(sess handler.Session, pkt *pb.Packet) {
	if h, ok := handlers[key(uint16(pkt.MainCmd), uint16(pkt.SubCmd))]; ok {
		h(sess, pkt)
		return
	}

	sess.Close()
}
