package niuniu

import (
	"time"

	"github.com/liangdas/mqantserver/gateway/network"
	"github.com/liangdas/mqantserver/gateway/router"
	"github.com/liangdas/mqantserver/internal/handler"
	"github.com/liangdas/mqantserver/internal/logger"
	"github.com/liangdas/mqantserver/internal/redis"
	"github.com/liangdas/mqantserver/utils"
	"github.com/spf13/viper"
	"google.golang.org/protobuf/proto"

	"github.com/liangdas/mqantserver/protocol/pb"
)

var redisGame *redis.RedisClient

func initMemPool() {
	utils.NPool.Register("pb.JoinReq", func() any {
		return &pb.JoinReq{}
	})
}

func initRedis() {
	rds, err := redis.NewRedisClient(&redis.Config{
		Host:     viper.GetString("redis.host"),
		Port:     viper.GetString("redis.port"),
		Password: viper.GetString("redis.password"),
		Db:       viper.GetInt("redis.db"),
	})

	if err != nil {
		logger.Errorf("Connect To Redis Failed, err=%v", err)
		return
	}

	redisGame = rds
	logger.Infof("Connect To Redis Success, addr=%v:%v", viper.GetString("redis.host"), viper.GetString("redis.port"))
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

	roomMgr.Run()

	initMemPool()

	initDB()

	initRedis()
}

func VerifyToken(token string) (int64, bool) {
	if token == "" {
		return 0, false
	}
	return 10001, true
}

func onHeartBeatReq(s *network.ClientSession, pkt *handler.NetPacket) {
	s.Send(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_HEARTBEAT_RSP), []byte{})
	s.LastPing = time.Now().Unix()
}

func onJoinReq(s *network.ClientSession, pkt *handler.NetPacket) {
	req := utils.NPool.Get("pb.JoinReq").(*pb.JoinReq)
	err := proto.Unmarshal(pkt.Body, req)
	if err != nil {
		s.Close()
		return
	}
	_, ok := VerifyToken(req.Token)
	if !ok {
		s.Close()
		return
	}

	network.BindUser(s, req.Uid)

	roomMgr.join(&network.SessionPacket{
		Session:   s,
		NetPacket: pkt,
	})

	req.Reset()
	utils.NPool.Put("pb.JoinReq", req)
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
