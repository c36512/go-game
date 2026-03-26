package network

import (
	"log"

	"github.com/liangdas/mqantserver/protocol/pb"
)

type ServerSession struct {
	stream     pb.GatewayStream_ConnectServer
	serverType string
	name       string
	sendCh     chan *pb.Packet
}

func NewServerSession(stream pb.GatewayStream_ConnectServer) *ServerSession {
	ss := &ServerSession{
		stream: stream,
		sendCh: make(chan *pb.Packet, 1024),
	}

	go ss.sendLoop()
	return ss
}

func (bs *ServerSession) GetSessionIndentify() string {
	return bs.name
}

func (s *ServerSession) SetServerInfo(info *pb.NotifyServerInfo) {
	s.name = info.Name
	s.serverType = info.ServerType
}

func (s *ServerSession) sendLoop() {
	for {
		select {
		case pkt, ok := <-s.sendCh:
			if !ok {
				return
			}
			s.stream.Send(pkt)
		}
	}
}

func (c ServerSession) SendToUser(uid int64, mainCmd uint16, subCmd uint16, body []byte) {
	select {
	case c.sendCh <- &pb.Packet{
		MainCmd: int32(mainCmd),
		SubCmd:  int32(subCmd),
		Uid:     uid,
		Payload: body,
	}:
	default:
		log.Println("send queue full uid=", uid)
	}

}

func (c *ServerSession) Send(mainCmd uint16, subCmd uint16, body []byte) {
	select {
	case c.sendCh <- &pb.Packet{
		MainCmd: int32(mainCmd),
		SubCmd:  int32(subCmd),
		Payload: body,
	}:
	default:
		log.Println("send queue full uid=", 0)
	}
}

func (s *ServerSession) Close() {
	close(s.sendCh)
}
