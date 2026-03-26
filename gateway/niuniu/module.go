package niuniu

import (
	"context"
	"encoding/json"
	"time"

	"github.com/liangdas/mqantserver/gateway/common"
	"github.com/liangdas/mqantserver/gateway/network"
	"github.com/liangdas/mqantserver/gateway/router"
	"github.com/liangdas/mqantserver/internal/handler"
	"github.com/liangdas/mqantserver/utils"
	"github.com/spf13/viper"
	"gitlab.kkpoker.life/poker/common/jwt"
	"google.golang.org/protobuf/proto"

	"github.com/liangdas/mqantserver/protocol/pb"
)

func initMemPool() {
	utils.NPool.Register("pb.JoinReq", func() any {
		return &pb.JoinReq{}
	})
}

func OnInit() {
	router.Register(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_CARD_DISPATCH_REQ), onCardDispatch)
	router.Register(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_CREATE_ROOM_REQ), onCreateRoomReq)
	router.Register(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_JOIN_REQ), onJoinReq)
	router.Register(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_HEARTBEAT_REQ), onHeartBeatReq)
	router.Register(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_LEAVE_REQ), onRoomMsg)
	router.Register(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_SIT_REQ), onRoomMsg)
	router.Register(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_KEEP_SIT_REQ), onRoomMsg)
	//router.Register(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_READY_REQ), onRoomMsg)
	router.Register(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_BET_REQ), onRoomMsg)
	router.Register(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_BET_PREV_REQ), onRoomMsg)
	router.Register(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_ROB_BANKER_REQ), onRoomMsg)
	//router.Register(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_PEEK_REQ), onRoomMsg)
	router.Register(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_SHOW_REQ), onRoomMsg)
	router.Register(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_TURN_BANKER_REQ), onRoomMsg)
	router.Register(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_SEND_EMOJI_REQ), onRoomMsg)
	router.Register(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_SEND_RED_PACKET_REQ), onRoomMsg)
	router.Register(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_BUY_IN_REQ), onRoomMsg)
	router.Register(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_RETRIEVE_REQ), onRoomMsg)

	roomMgr.Run()

	initMemPool()

	common.InitDB("niuniu")

	common.InitRedis("lobby", "MaintainNoticeRedis", "GatewayRedis15")

	common.InitEventPublisher(common.RedisMap["lobby"].Client)

	jwt.SetSecret(viper.GetString("jwt-dz.iss"), viper.GetString("jwt-dz.secret"))
}

func onHeartBeatReq(s *network.ClientSession, pkt *handler.NetPacket) {
	s.Send(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_HEARTBEAT_RSP), []byte{})
	s.LastPing = time.Now().Unix()
}

func onJoinReq(s *network.ClientSession, pkt *handler.NetPacket) {
	var req pb.JoinReq
	err := proto.Unmarshal(pkt.Body, &req)
	if err != nil {
		s.CloseNoCallback()
		return
	}

	var rsp pb.JoinRsp
	for {
		mp, err := jwt.VerifyJwt(req.Token)
		if err != nil {
			rsp.Result = 11
			break
		}
		if uid, ok := mp["uid"]; !ok {
			rsp.Result = 11
			break
		} else {
			req.Uid = int64(uid.(float64))
		}

		if roomId, ok := mp["roomId"]; !ok {
			rsp.Result = 11
			break
		} else {
			req.RoomId = roomId.(string)
		}

		if password, ok := mp["password"]; !ok {
			rsp.Result = 12
		} else {
			ctx := context.Background()
			strCmd := common.RedisMap["lobby"].Client.HGet(ctx, common.GetNiuNiuRoomKey(req.RoomId), "password")
			if strCmd.Err() != nil {
				rsp.Result = -1
				break
			}
			val, err := strCmd.Result()
			if err == nil {
				rsp.Result = -1
				break
			}
			if val != password {
				rsp.Result = 12
			}
		}

		break
	}

	if rsp.Result != 0 && viper.GetBool("jwt-dz.enableVerify") {
		data, _ := json.Marshal(&rsp)
		s.Send(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_JOIN_RSP), data)
		return
	}

	network.BindUser(s, req.Uid)

	roomMgr.join(&network.SessionPacket{
		Session:   s,
		NetPacket: pkt,
	})
}

func onCreateRoomReq(s *network.ClientSession, pkt *handler.NetPacket) {
	roomMgr.create(&network.SessionPacket{
		Session:   s,
		NetPacket: pkt,
	})
}

func onCardDispatch(s *network.ClientSession, pkt *handler.NetPacket) {
	roomMgr.dispatchCard(&network.SessionPacket{
		Session:   s,
		NetPacket: pkt,
	})
}

// 房间内消息，不需要走RoomMgr，防止大锁
func onRoomMsg(s *network.ClientSession, pkt *handler.NetPacket) {
	room, ok := s.GetInterface("room").(*NiuNiuRoom)
	if !ok || room == nil {
		return
	}
	spkt := &network.SessionPacket{
		NetPacket: pkt,
		Session:   s,
	}

	room.PutNetMsg(spkt)
}
