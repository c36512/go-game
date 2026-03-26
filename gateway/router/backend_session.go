package router

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"github.com/liangdas/mqantserver/gateway/network"
	"github.com/liangdas/mqantserver/internal/handler"
	"github.com/liangdas/mqantserver/internal/logger"
	"github.com/liangdas/mqantserver/protocol/pb"
	"google.golang.org/protobuf/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type BackendSession struct {
	addr      string
	name      string
	client    pb.GatewayStreamClient
	stream    pb.GatewayStream_ConnectClient
	mu        sync.Mutex
	num       int32 //服务器人数
	cap       int32
	severType string
	KV        sync.Map
}

func (bs *BackendSession) GetSessionIndentify() string {
	return bs.name
}

func (s *BackendSession) GetInterface(key string) interface{} {
	v, ok := s.KV.Load(key)
	if !ok {
		return ""
	}
	return v
}

func (s *BackendSession) SetInterface(key string, val interface{}) {
	s.KV.Store(key, val)
}

func initBackendMsgHandler(mgr *BackendServerMgr) {
	mgr.backendServerMsgHandler = handler.NewMsgHandlerMgr()
	mgr.backendServerMsgHandler.Register(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.ServerMsgID_NOTIFY_SERVER_INFO), &pb.NotifyServerInfo{}, onBackendNotifyNum)
}

func onBackendNotifyNum(sess handler.Session, msg proto.Message) {
	req := msg.(*pb.NotifyServerInfo)
	conn := sess.(*BackendSession)

	atomic.StoreInt32(&conn.num, req.Num)
	atomic.StoreInt32(&conn.cap, req.Cap)
}

func NewLogicConn(name, addr string) *BackendSession {
	return &BackendSession{name: name, addr: addr}
}

func (bs *BackendSession) Connect() {
	for {
		conn, err := grpc.NewClient(
			bs.addr,
			grpc.WithTransportCredentials(insecure.NewCredentials()),
		)
		if err != nil {
			time.Sleep(time.Second)
			continue
		}

		bs.client = pb.NewGatewayStreamClient(conn)
		stream, err := bs.client.Connect(context.Background())
		if err != nil {
			logger.Errorf("connect failed, err=%v", err)
			time.Sleep(time.Second)
			continue
		}

		logger.Infof("Connect %v Success, Addr %v", bs.name, bs.addr)
		bs.stream = stream
		go bs.recvLoop()
		return
	}
}

func (bs *BackendSession) handlePublicMsg(pkt *pb.Packet) bool {
	return ServerMgr.backendServerMsgHandler.Dispatch(bs, &handler.NetPacket{
		MainCmd:   uint16(pkt.MainCmd),
		SubCmd:    uint16(pkt.SubCmd),
		Body:      pkt.Payload,
		Timestamp: time.Now(),
	})
}

func (bs *BackendSession) recvLoop() {
	for {
		pkt, err := bs.stream.Recv()
		if err != nil {
			logger.Errorf("logic disconnected, reconnect...")
			bs.Connect()
			return
		}

		if bs.handlePublicMsg(pkt) {
			continue
		}

		session, ok := network.GetUserSession(int64(pkt.Uid))
		if !ok || session == nil {
			continue
		}

		session.Send(uint16(pkt.MainCmd), uint16(pkt.SubCmd), pkt.Payload)
		logger.Infof("Gateway recv push uid=%d cmd=%d:%d payloadLen=%v\n",
			pkt.Uid, pkt.MainCmd, pkt.SubCmd, len(pkt.Payload))
	}
}

func (bs *BackendSession) SendToUser(uid int64, mainCmd uint16, subCmd uint16, body []byte) {
	bs.mu.Lock()
	defer bs.mu.Unlock()
	_ = bs.stream.Send(&pb.Packet{
		MainCmd: int32(mainCmd),
		SubCmd:  int32(subCmd),
		Uid:     uid,
		Payload: body,
	})
}

func (bs *BackendSession) Send(mainCmd uint16, subCmd uint16, body []byte) {
	bs.mu.Lock()
	defer bs.mu.Unlock()
	_ = bs.stream.Send(&pb.Packet{
		MainCmd: int32(mainCmd),
		SubCmd:  int32(subCmd),
		Payload: body,
	})
}

func (bs *BackendSession) Close() {

}
