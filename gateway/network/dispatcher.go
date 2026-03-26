package network

import "github.com/liangdas/mqantserver/internal/handler"

type Dispatcher func(s *ClientSession, pkt *handler.NetPacket)

var dispatchFunc Dispatcher

func RegisterDispatcher(d Dispatcher) {
	dispatchFunc = d
}
