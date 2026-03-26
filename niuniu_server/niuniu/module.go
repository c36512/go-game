package niuniu

import (
	"github.com/liangdas/mqantserver/internal/handler"
	"github.com/liangdas/mqantserver/niuniu_server/network"
	"github.com/liangdas/mqantserver/utils"
	"google.golang.org/protobuf/proto"

	"github.com/liangdas/mqantserver/protocol/pb"
)

func initMemPool() {
	utils.NPool.Register("pb.JoinReq", func() any {
		return &pb.JoinReq{}
	})
}

func OnInit() {
	network.Register(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_CARD_DISPATCH_REQ), onCardDispatch)
	network.Register(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_CREATE_ROOM_REQ), onCreateRoomReq)
	network.Register(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_JOIN_REQ), onJoinReq)
	network.Register(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_LEAVE_REQ), onRoomMsg)
	network.Register(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_SIT_REQ), onRoomMsg)
	network.Register(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_READY_REQ), onRoomMsg)
	network.Register(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_BET_REQ), onRoomMsg)
	network.Register(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_BET_PREV_REQ), onRoomMsg)
	network.Register(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_ROB_BANKER_REQ), onRoomMsg)
	network.Register(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_PEEK_REQ), onRoomMsg)
	network.Register(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_SHOW_REQ), onRoomMsg)

	initMemPool()

	InitDB()
}

func VerifyToken(token string) (int64, bool) {
	if token == "" {
		return 0, false
	}
	return 10001, true
}

func onJoinReq(s handler.Session, pkt *pb.Packet) {
	req := utils.NPool.Get("pb.JoinReq").(*pb.JoinReq)
	err := proto.Unmarshal(pkt.Payload, req)
	if err != nil {
		s.Close()
		return
	}
	roomMgr.join(&handler.SessionPacket{
		Session: s,
		MainCmd: uint16(pkt.MainCmd),
		SubCmd:  uint16(pkt.SubCmd),
		Body:    pkt.Payload,
	})
}

func onCreateRoomReq(s handler.Session, pkt *pb.Packet) {
	roomMgr.create(&handler.SessionPacket{
		Session: s,
		MainCmd: uint16(pkt.MainCmd),
		SubCmd:  uint16(pkt.SubCmd),
		Body:    pkt.Payload,
	})
}

func onCardDispatch(s handler.Session, pkt *pb.Packet) {
	roomMgr.dispatchCard(&handler.SessionPacket{
		Session: s,
		MainCmd: uint16(pkt.MainCmd),
		SubCmd:  uint16(pkt.SubCmd),
		Body:    pkt.Payload,
	})

}

// 房间内消息，不需要走RoomMgr，防止大锁
func onRoomMsg(s handler.Session, pkt *pb.Packet) {
	room, ok := s.GetInterface("room").(*NiuNiuRoom)
	if !ok || room == nil {
		return
	}
	spkt := &handler.SessionPacket{
		Session: s,
		MainCmd: uint16(pkt.MainCmd),
		SubCmd:  uint16(pkt.SubCmd),
		Body:    pkt.Payload,
	}

	room.PutNetMsg(spkt)
}
