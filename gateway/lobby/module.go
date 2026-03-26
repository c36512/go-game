package lobby

import (
	"context"

	"github.com/liangdas/mqantserver/gateway/common"
	"github.com/liangdas/mqantserver/gateway/network"
	"github.com/liangdas/mqantserver/gateway/router"
	"github.com/liangdas/mqantserver/internal/handler"
	"github.com/liangdas/mqantserver/internal/logger"
	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
	"gitlab.kkpoker.life/poker/common/jwt"
	"google.golang.org/protobuf/proto"

	"github.com/liangdas/mqantserver/protocol/pb"
)

var clubMgr *ClubManager

func OnInit() {
	router.Register(uint16(pb.ModuleID_MODULE_LOBBY), uint16(pb.MsgID_GET_CLUB_NIUNIU_ROOM_REQ), onGetClubNiuNiuRoomReq)

	common.InitDB("niuniu", "accounts")

	common.InitRedis("lobby")

	jwt.SetSecret(viper.GetString("jwt-dz.iss"), viper.GetString("jwt-dz.secret"))

	clubMgr = NewClubMgr()

	go SubscribeClubEvents(context.Background(), common.RedisMap["lobby"].Client)
}

func onGetClubNiuNiuRoomReq(session *network.ClientSession, pkt *handler.NetPacket) {
	var req pb.GetClubNiuNiuRoomReq
	proto.Unmarshal(pkt.Body, &req)

	var rsp pb.GetClubNiuNiuRoomRsp
	var club *ClubCacheInfo
	for {
		vals, err := jwt.VerifyJwt(req.Token)
		if err == nil {
			rsp.Result = 1
			break
		}

		uid, ok := vals["uid"].(int64)
		if !ok {
			rsp.Result = -1
			break
		}
		session.UserID = uid
		clubId, err := common.GetUserLastClubId(int32(uid))
		if err != nil && err != redis.Nil {
			rsp.Result = -1
		}

		club = clubMgr.getClubByID(clubId)
		if club == nil {
			logger.Errorf("getClubByID failed")
			rsp.Result = 6
			break
		}
		break
	}

	if rsp.Result != 0 {
		data, _ := proto.Marshal(&rsp)
		session.Send(uint16(pb.ModuleID_MODULE_LOBBY), uint16(pb.MsgID_GET_CLUB_NIUNIU_ROOM_RSP), data)
		return
	}

	club.AddSession(session)
}
