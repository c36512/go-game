package niuniu

import (
	"context"
	"fmt"
	"math/rand"
	"reflect"
	"slices"
	"time"

	"github.com/liangdas/mqantserver/gateway/common"
	"github.com/liangdas/mqantserver/gateway/network"
	roomcoin "github.com/liangdas/mqantserver/gateway/niuniu/room/coin"
	roomim "github.com/liangdas/mqantserver/gateway/niuniu/room/im"
	"github.com/liangdas/mqantserver/internal/logger"
	"github.com/liangdas/mqantserver/internal/model"
	"github.com/liangdas/mqantserver/protocol/pb"
	"github.com/liangdas/mqantserver/utils"
	"github.com/spf13/viper"
	"go.uber.org/zap/zapcore"
	"google.golang.org/protobuf/proto"
)

type handlerInfo struct {
	handler msgHandler
	msg     proto.Message
}

type msgHandler func(*network.ClientSession, proto.Message)

func (r *NiuNiuRoom) RegistNetMsg() {
	r.registNetMsgHandler(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_JOIN_REQ), &pb.JoinReq{}, r.onJoinReq)
	r.registNetMsgHandler(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_SIT_REQ), &pb.SitReq{}, r.onSitReq)
	r.registNetMsgHandler(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_KEEP_SIT_REQ), &pb.KeepSitReq{}, r.onKeepSitReq)
	r.registNetMsgHandler(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_LEAVE_REQ), &pb.LeaveReq{}, r.onLeaveReq)
	r.registNetMsgHandler(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_READY_REQ), &pb.ReadyReq{}, r.onReadyReq)
	r.registNetMsgHandler(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_BET_REQ), &pb.BetReq{}, r.onBetReq)
	r.registNetMsgHandler(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_ROB_BANKER_REQ), &pb.RobBankerReq{}, r.onRobBankReq)
	r.registNetMsgHandler(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_PEEK_REQ), &pb.PeekReq{}, r.onPeekReq)
	r.registNetMsgHandler(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_SHOW_REQ), &pb.ShowReq{}, r.onShowReq)
	r.registNetMsgHandler(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_BET_PREV_REQ), &pb.BetPrevReq{}, r.onBetPrevReq)
	r.registNetMsgHandler(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_TURN_BANKER_REQ), &pb.TurnBankerReq{}, r.onTurnBankerReq)
	r.registNetMsgHandler(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_SEND_EMOJI_REQ), &pb.SendEmojiReq{}, r.onSendEmojiReq)
	// 静音某个用户
	r.registNetMsgHandler(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_SET_IM_MUTE_REQ), &pb.SetImMuteReq{}, r.onSetIMMuteReq)
	// 发红包请求
	r.registNetMsgHandler(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_SEND_RED_PACKET_REQ), &pb.SendRedPacketReq{}, r.onSendRedPacketReq)
	//买入
	r.registNetMsgHandler(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_BUY_IN_REQ), &pb.SendRedPacketReq{}, r.onBuyInReq)
	//撤码
	r.registNetMsgHandler(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_RETRIEVE_REQ), &pb.SendRedPacketReq{}, r.onRetrieveReq)
}

func (r *NiuNiuRoom) registNetMsgHandler(mainCmd uint16, subCmd uint16, msg proto.Message, handler msgHandler) {
	cmd := uint32(mainCmd)<<16 | uint32(subCmd)
	if _, ok := r.NetMsgHandler[cmd]; ok {
		logger.Fatalf("Repeated cmd,main:%v,sub:%v", mainCmd, subCmd)
		return
	}

	r.NetMsgHandler[cmd] = &handlerInfo{
		msg:     msg,
		handler: handler,
	}
}

func (r *NiuNiuRoom) onNetMsg(pkt *network.SessionPacket) {
	if r.stage == pb.GameStage_STAGE_DISMISS {
		return
	}

	key := uint32(pkt.MainCmd)<<16 | uint32(pkt.SubCmd)
	handler := r.NetMsgHandler[key]
	req := reflect.New(reflect.TypeOf(handler.msg).Elem()).Interface()
	err := proto.Unmarshal(pkt.Body, req.(proto.Message))
	if err != nil {
		logger.Errorf("Bad data from %v", pkt.Session.Conn.RemoteAddr())
		r.onOffline(pkt.Session.GetUserId())
		pkt.Session.CloseNoCallback()
		return
	}

	if logger.Enabled(zapcore.DebugLevel) {
		logger.Debugf("RecvFrom User %v:mainCmd=%v,subCmd=%v,data=%v,handleDuration=%v",
			pkt.Session.GetUserId(), pb.ModuleID(pkt.MainCmd), pb.MsgID(pkt.SubCmd),
			common.ProtoToJson(req.(proto.Message)), time.Since(pkt.Timestamp))
	}
	handler.handler(pkt.Session, req.(proto.Message))
}

// 玩家进入房间
func (r *NiuNiuRoom) onJoinReq(session *network.ClientSession, msg proto.Message) {
	req := msg.(*pb.JoinReq)
	var p *Player = nil
	var ok bool

	rsp := &pb.JoinRsp{
		Result: 0,
	}
	for {
		if p, ok = r.player[session.GetUserId()]; !ok {
			if len(r.player) >= int(r.config.MaxPlayer) {
				rsp.Result = 1
				break
			}

			initGold := req.Gold
			if initGold <= 0 {
				initGold = 10000
			}

			p = NewPlayer(session.GetUserId(), float32(initGold))
			p.HeadId = int32(rand.Intn(10)) + 1
			r.player[p.Uid] = p

			playerInfo := &model.BasePlayer{
				Uid:      int32(p.Uid),
				HeadID:   p.HeadId,
				NickName: fmt.Sprintf("User_%d", req.Uid),
			}

			index, found := slices.BinarySearchFunc(
				r.enterPlayer,
				int32(p.Uid),
				func(p *model.BasePlayer, uid int32) int {
					return int(p.Uid - uid)
				},
			)
			if !found {
				r.enterPlayer = slices.Insert(r.enterPlayer, index, playerInfo)
			} else {
				info := r.enterPlayer[index]
				info.HeadID = playerInfo.HeadID
				info.NickName = playerInfo.NickName
			}
		}
		break
	}

	if rsp.Result != 0 {
		r.sendMsgToSession(session, pb.MsgID_JOIN_RSP, rsp)
		return
	}

	r.session[p.Uid] = session
	session.SetInterface("room", r)

	p.online()

	bro := &pb.JoinBro{
		Player: p.packPlayer(p.IsShow, false),
	}
	r.sendMsgExcept(p.Uid, pb.MsgID_JOIN_BRO, bro)

	rsp.Stage = r.stage
	rsp.Players = r.packAllFor(p)
	rsp.BetHighMark = r.betHighMark
	rsp.NotBetHighMark = r.notBetHighMark
	rsp.StageRemain = r.getStageDuration(r.stage) - int32(time.Since(r.StageBegin).Seconds())
	rsp.Config = r.config
	rsp.TotalBet = r.totalBet
	rsp.Banker = r.banker
	rsp.SettleInfo = r.settleInfo
	rsp.IsMidStand = utils.Contains(r.midStand, p.Uid)
	imMuteUids, err := roomim.LoadPlayerMuteList(r.roomId, r.voiceMute, p.Uid)
	rsp.ImMuteUids = imMuteUids
	if err != nil {
		logger.Errorf("roomim.LoadPlayerMuteList failed, roomId=%v, uid=%v, err=%v", r.roomId, p.Uid, err)
	}
	// 房间开启 IM 时，在玩家进房响应里附带 IM 房标识和 token。
	if r.config.EnableVoice {
		imInfo, err := roomim.BuildJoinIMInfo(context.Background(), r.roomId, p.Uid)
		rsp.ImRoomId = imInfo.IMRoomID
		rsp.ImToken = imInfo.IMToken
		rsp.ImAppKey = imInfo.IMAppKey
		if err != nil {
			// token 获取失败时不拦截进房，只记录日志，避免影响主流程。
			logger.Errorf("roomim.BuildJoinIMInfo failed, roomId=%v, uid=%v, err=%v", r.roomId, p.Uid, err)
		}
	}
	r.sendMsgTo(p.Uid, pb.MsgID_JOIN_RSP, rsp)

	network.PutJob(func() {
		r.UpdateUserGame(int32(p.Uid), r.roomId)
	})
}

// 玩家离开房间
func (r *NiuNiuRoom) onLeaveReq(session *network.ClientSession, msg proto.Message) {
	p := r.getPlayer(session.GetUserId())
	if p == nil {
		session.CloseNoCallback()
		return
	}

	//req := msg.(*pb.LeaveReq)
	rsp := &pb.LeaveRsp{}

	bro := &pb.LeaveBro{
		Uid:    []int64{p.Uid},
		Status: 0,
	}

	p.LeaveStatus = 1
	bro.Status = 0

	p.offline(r.round)
	//如果玩家不在游戏中，且没有下注和留座，那么通知客户端移除玩家实例
	if !p.isKeepSit() &&
		!utils.Contains(r.keepSit, p.Uid) &&
		(r.stage == pb.GameStage_STAGE_WAIT_READY || (!p.isSit() && len(p.SitBet) == 0)) {
		bro.Status = 2
	}
	r.sendMsgToSession(session, pb.MsgID_LEAVE_RSP, rsp)
	r.sendMsgToAll(pb.MsgID_LEAVE_BRO, bro)
	if bro.Status == 2 {
		//玩家主动离开，直接删除，不调用回调
		session.CloseCallback = nil
		r.delPlayer(p.Uid)
	}
}

// 玩家坐下
func (r *NiuNiuRoom) onSitReq(session *network.ClientSession, msg proto.Message) {
	p := r.getPlayer(session.GetUserId())
	if p == nil {
		session.CloseNoCallback()
		return
	}

	req := msg.(*pb.SitReq)
	isMidStand := utils.Contains(r.midStand, p.Uid)
	var enterInfo *model.BasePlayer
	var result int32 = 0
	//用于测试机器人，后续需要屏蔽掉
	if req.Sit == -1 {
		req.Sit = r.getFreeSit()
	}
	for {
		if req.Sit < 0 || req.Sit > r.getMaxSit() {
			result = -1
			break
		}

		if req.Sit > 0 && p.isSit() && !isMidStand {
			result = 4
			break
		}

		if req.Sit == 0 && !p.isSit() && isMidStand {
			result = 1
			break
		}

		if req.Sit > 0 && !p.isSit() && !isMidStand && p.Gold < float32(r.config.LowMarkSit) {
			result = 2
			break
		}

		if req.Sit > 0 && !isMidStand && !r.isSitFree(req.Sit) {
			result = 3
			break
		}

		enterInfo = r.findEnterPlayer(p.Uid)
		if enterInfo == nil {
			session.CloseNoCallback()
			return
		}

		/*
			if enterInfo.StashGold+enterInfo.Gold > p.StashGold+p.RemainGold+int32(p.Gold) {
				result = 5
				break
			}
		*/

		break
	}

	rsp := &pb.SitRsp{
		Result: result,
		Sit:    req.Sit,
	}

	if result != 0 {
		r.sendMsgToSession(session, pb.MsgID_SIT_RSP, rsp)
		return
	}

	if p.isKeepSit() {
		tag := p.getKeepSitTag()
		p.KeepSitStart = time.Time{}
		r.DelDelayCall(tag)
	}

	r.keepSit = slices.DeleteFunc(r.keepSit, func(v int64) bool {
		return v == p.Uid
	})

	if isMidStand {
		r.midStand = slices.DeleteFunc(r.midStand, func(v int64) bool {
			return v == p.Uid
		})
	} else {
		if p.IsXian && r.stage != pb.GameStage_STAGE_WAIT_READY {
			r.midStand = append(r.midStand, p.Uid)
			rsp.Status = 1
		} else {
			r.playerSit(p, req.Sit)

			bro := &pb.SitBro{
				Uid:  []int64{p.Uid},
				Sit:  p.Sit,
				Gold: int32(p.Gold),
			}

			//如果需要买入（玩家新进入游戏）
			/*
				if req.Sit > 0 {
					if enterInfo.StashGold+enterInfo.Gold > 0 {
						p.buyIn(enterInfo.StashGold + enterInfo.Gold)
					}

					if r.config.MinBuyIn > int32(p.Gold) {
						bro.BuyingRemain = viper.GetInt32("game.buyin_time")
						p.BuyInStart = time.Now()
						key := fmt.Sprintf("buy_in_%v", p.Uid)
						r.AddDelayCall(key, time.Duration(bro.BuyingRemain)*time.Second, func() {
							r.playerSit(p, 0)
							bro1 := &pb.SitBro{
								Uid: []int64{p.Uid},
								Sit: 0,
							}
							r.sendMsgToAll(pb.MsgID_SIT_BRO, bro1)
						})
					}
				}
			*/

			r.sendMsgToAll(pb.MsgID_SIT_BRO, bro)
		}
	}
	r.sendMsgToSession(session, pb.MsgID_SIT_RSP, rsp)
}

// 玩家坐下
func (r *NiuNiuRoom) onKeepSitReq(session *network.ClientSession, msg proto.Message) {
	p := r.getPlayer(session.GetUserId())
	if p == nil {
		session.CloseNoCallback()
		return
	}

	req := msg.(*pb.KeepSitReq)
	var result int32 = 0
	for {
		if !p.isSit() {
			//玩家没有坐下
			result = 1
			break
		}

		if req.IsStand && p.isKeepSit() {
			//已经是离桌留座状态
			result = 2
			break
		}

		if !req.IsStand && !p.isKeepSit() {
			//不是离桌留座状态
			result = 3
			break
		}

		break
	}

	rsp := &pb.KeepSitRsp{
		Result: result,
	}

	if rsp.Result != 0 {
		r.sendMsgToSession(session, pb.MsgID_KEEP_SIT_RSP, rsp)
		return
	}

	bro := &pb.KeepSitBro{
		Uid: []int64{p.Uid},
	}

	tag := p.getKeepSitTag()
	if req.IsStand {
		if r.stage == pb.GameStage_STAGE_WAIT_READY {
			bro.TimeRemain = viper.GetInt32("game.keep_sit_time")
			r.onPlayerKeepSit(p)
		} else {
			r.keepSit = append(r.keepSit, p.Uid)
			r.sendMsgToSession(session, pb.MsgID_KEEP_SIT_RSP, rsp)
			return
		}
	} else {
		p.KeepSitStart = time.Time{}
		bro.TimeRemain = -1
		r.DelDelayCall(tag)
		r.keepSit = slices.DeleteFunc(r.keepSit, func(i int64) bool {
			return i == p.Uid
		})
	}
	r.sendMsgToSession(session, pb.MsgID_KEEP_SIT_RSP, rsp)
	r.sendMsgToAll(pb.MsgID_KEEP_SIT_BRO, bro)
}

// 玩家准备
func (r *NiuNiuRoom) onReadyReq(session *network.ClientSession, msg proto.Message) {
	p := r.getPlayer(session.GetUserId())
	if p == nil {
		session.CloseNoCallback()
		return
	}

	req := msg.(*pb.ReadyReq)
	var result int32 = 0
	for {
		if !p.isSit() {
			result = 2
			break
		}

		if r.stage != pb.GameStage_STAGE_WAIT_READY {
			result = 1
			break
		}

		break
	}

	rsp := &pb.ReadyRsp{
		Result: result,
	}
	r.sendMsgToSession(session, pb.MsgID_READY_RSP, rsp)

	if result != 0 {
		return
	}

	p.IsReady = req.Ready

	bro := &pb.ReadyBro{
		Uid:   p.Uid,
		Ready: p.IsReady,
	}
	r.sendMsgToAll(pb.MsgID_READY_BRO, bro)
}

// 玩家下注
func (r *NiuNiuRoom) onBetReq(session *network.ClientSession, msg proto.Message) {
	p := r.getPlayer(session.GetUserId())
	if p == nil {
		session.CloseNoCallback()
		return
	}

	req := msg.(*pb.BetReq)
	var result int32 = 0
	var sp *Player
	for {
		//座位号错误
		if req.Sit < 1 || req.Sit > r.getMaxSit() {
			result = 1
			break
		}

		//玩家在下注阶段开始后进入游戏的
		if !p.IsPlay {
			result = 2
			break
		}

		//不是下注阶段
		if r.stage != pb.GameStage_STAGE_BET {
			result = 2
			break
		}

		//金额不够
		if int32(p.Gold)-p.TotalBet < req.Bet {
			result = 9
			break
		}

		//不能外围下注
		if !r.config.OuterBet && !p.isSit() {
			result = 3
			break
		}

		//闲家不能给除自己以外的玩家下注
		if p.isSit() && req.Sit != p.Sit {
			result = 4
			break
		}

		//下注的座位为空
		sp = r.getSitPlayer(req.Sit)
		if sp == nil {
			result = 5
			break
		}

		//不能给庄家下注
		if r.banker == sp.Uid {
			result = 10
			break
		}

		//庄家不能下注
		if r.banker == p.Uid {
			result = 6
			break
		}

		/*
			if p.TotalBet+req.Bet > int32(p.Gold)/int32(r.getNiuTypeMultiply(NIU_NIU)) ||
				p.TotalBet+req.Bet > r.config.MaxBet {
				result = 7
				break
			}
		*/

		//已经下注的玩家或者外围的下注限红
		if (len(p.SitBet) > 0 || !p.isSit()) && req.Bet > r.betHighMark {
			result = 7
			break
		}

		//没有下注的闲家下注限红
		if len(p.SitBet) == 0 && p.isSit() && req.Bet > r.notBetHighMark {
			result = 7
			break
		}

		break
	}

	rsp := &pb.BetRsp{
		Result: result,
	}
	r.sendMsgToSession(session, pb.MsgID_BET_RSP, rsp)

	if result != 0 {
		return
	}

	r.addBet(req.Sit, p.Uid)
	p.setSitBet(req.Sit, req.Bet, sp.Uid)
	r.totalBet[req.Sit] += req.Bet
	r.betHighMark, r.notBetHighMark = r.getHighMarkBet()

	bro := &pb.BetBro{
		List: []*pb.BetInfo{
			{
				Uid:      p.Uid,
				Sit:      req.Sit,
				Bet:      req.Bet,
				XianBet:  sp.getSitBet(req.Sit),
				TotalBet: r.totalBet[req.Sit],
				Gold:     p.Gold - float32(p.TotalBet),
				SitBet:   p.getSitBet(req.Sit),
			},
		},
		BetHighMark:    r.betHighMark,
		NotBetHighMark: r.notBetHighMark,
	}
	r.sendMsgToAll(pb.MsgID_BET_BRO, bro)
}

// 玩家下注
func (r *NiuNiuRoom) onBetPrevReq(session *network.ClientSession, msg proto.Message) {
	p := r.getPlayer(session.GetUserId())
	if p == nil {
		session.CloseNoCallback()
		return
	}

	var result int32 = 0
	for {
		if r.stage != pb.GameStage_STAGE_BET {
			result = 2
			break
		}

		if !r.config.OuterBet && !p.isSit() {
			result = 3
			break
		}

		if len(p.PreSitBet) == 0 {
			result = 6
			break
		}

		//庄家不能下注
		if r.banker == p.Uid {
			result = 4
			break
		}

		if len(p.SitBet) > 0 {
			result = 5
			break
		}

		flag := true
		var totalBet int32
		for k, v := range p.PreSitBet {
			totalBet += v.bet
			sp := r.getSitPlayer(k)
			if sp == nil || sp.Uid != v.uid || p.Uid == r.banker || int32(p.Gold) < totalBet {
				flag = false
				break
			}
		}

		if totalBet > r.notBetHighMark {
			flag = false
		}

		if !flag {
			result = 5
			break
		}

		break
	}

	rsp := &pb.BetPrevRsp{
		Result: result,
	}

	if result != 0 {
		r.sendMsgToSession(session, pb.MsgID_BET_PREV_RSP, rsp)
		return
	}

	betList := make([]*pb.BetInfo, 0)
	for k, v := range p.PreSitBet {
		sp := r.getSitPlayer(k)
		if sp == nil {
			continue
		}
		r.totalBet[k] += v.bet
		p.setSitBet(k, v.bet, v.uid)
		r.addBet(k, p.Uid)

		//该座位下玩家自己投注的数量
		betList = append(betList, &pb.BetInfo{
			Sit:      k,
			Bet:      v.bet,
			XianBet:  sp.getSitBet(k),
			TotalBet: r.totalBet[k],
			Uid:      p.Uid,
			Gold:     p.Gold - float32(p.TotalBet),
			SitBet:   p.getSitBet(k),
		})
	}

	r.betHighMark, r.notBetHighMark = r.getHighMarkBet()

	bro := &pb.BetBro{
		List:           betList,
		BetHighMark:    r.betHighMark,
		NotBetHighMark: r.notBetHighMark,
	}
	r.sendMsgToAll(pb.MsgID_BET_BRO, bro)
}

// 玩家抢庄
func (r *NiuNiuRoom) onRobBankReq(session *network.ClientSession, _ proto.Message) {
	p := r.getPlayer(session.GetUserId())
	if p == nil {
		session.CloseNoCallback()
		return
	}

	var result int32 = 0
	for {
		if r.stage != pb.GameStage_STAGE_ROB_BANKER {
			result = 2
			break
		}

		if r.config.BankerMode != pb.GameMode_MODE_ROB_BANKER {
			result = 3
			break
		}

		break
	}

	rsp := &pb.RobBankerRsp{
		Result: result,
	}

	r.sendMsgToSession(session, pb.MsgID_ROB_BANKER_RSP, rsp)
}

// 搓牌
func (r *NiuNiuRoom) onPeekReq(session *network.ClientSession, msg proto.Message) {
	p := r.getPlayer(session.GetUserId())
	if p == nil {
		session.CloseNoCallback()
		return
	}

	req := msg.(*pb.PeekReq)
	var sp *Player
	var result int32 = 0
	for {
		if r.stage != pb.GameStage_STAGE_PEEK {
			result = 2
			break
		}

		if len(p.SitBet) == 0 && p.Uid != r.banker {
			result = 3
			break
		}

		if req.Sit == 0 {
			req.Sit = p.getMaxBetSit()
		}

		sp = r.getSitPlayer(req.Sit)
		if sp == nil {
			result = 4
			break
		}

		break
	}

	rsp := &pb.PeekRsp{
		Result: result,
	}

	if result != 0 {
		r.sendMsgToSession(session, pb.MsgID_PEEK_RSP, rsp)
		return
	}

	if p.Uid == r.banker {
		req.Sit = p.Sit
	}

	sp.calcNiuType()

	rsp.HandResult = &pb.HandResult{
		Type:       pb.NiuType(sp.NiuType),
		Multiplier: r.getNiuTypeMultiply(sp.NiuType),
		SortedCard: &pb.HandCards{
			Cards: sp.packCard(),
		},
	}
	r.sendMsgToSession(session, pb.MsgID_PEEK_RSP, rsp)

	bro := &pb.PeekBro{
		Uid: p.Uid,
		Sit: sp.Sit,
	}

	r.sendMsgToAll(pb.MsgID_PEEK_BRO, bro)
}

func (r *NiuNiuRoom) onShowReq(session *network.ClientSession, _ proto.Message) {
	p := r.getPlayer(session.GetUserId())
	if p == nil {
		session.CloseNoCallback()
		return
	}

	var result int32 = 0
	for {
		if r.stage != pb.GameStage_STAGE_PEEK {
			result = 2
			break
		}

		if !p.IsPlay {
			result = 3
			break
		}

		break
	}

	rsp := &pb.ShowRsp{
		Result: result,
	}
	r.sendMsgToSession(session, pb.MsgID_SHOW_RSP, rsp)

	if result != 0 || p.IsShow {
		return
	}

	p.IsShow = true
	p.calcNiuType()

	bro := &pb.ShowBro{
		Uid: p.Uid,
		HandResult: &pb.HandResult{
			Type:       pb.NiuType(p.NiuType),
			Multiplier: r.getNiuTypeMultiply(p.NiuType),
			SortedCard: &pb.HandCards{
				Cards: p.packCard(),
			},
		},
	}

	r.sendMsgToAll(pb.MsgID_SHOW_BRO, bro)

	if r.isAllShow() {
		r.StartTimer(time.Second, r.onSettle)
	}
}

func (r *NiuNiuRoom) onSendEmojiReq(session *network.ClientSession, msg proto.Message) {
	p := r.getPlayer(session.GetUserId())
	if p == nil {
		session.CloseNoCallback()
		return
	}

	req := msg.(*pb.SendEmojiReq)
	rsp := &pb.SendEmojiRsp{}

	for {
		break
	}

	if rsp.Result != 0 {
		r.sendMsgToSession(session, pb.MsgID_SEND_EMOJI_RSP, rsp)
		return
	}

	bro := &pb.SendEmojiBro{
		Sender:   p.Uid,
		Receiver: req.Receiver,
		EmojiId:  req.EmojiId,
	}
	r.sendMsgToAll(pb.MsgID_SEND_EMOJI_BRO, bro)
}

// 玩家下注
func (r *NiuNiuRoom) onTurnBankerReq(session *network.ClientSession, msg proto.Message) {
	p := r.getPlayer(session.GetUserId())
	if p == nil {
		session.CloseNoCallback()
		return
	}

	req := msg.(*pb.TurnBankerReq)
	rsp := &pb.TurnBankerRsp{}
	for {
		if r.stage != pb.GameStage_STAGE_TURN_BANKER {
			rsp.Result = -1
			break
		}

		if r.banker != p.Uid {
			rsp.Result = 1
			break
		}

		break
	}

	if rsp.Result != 0 {
		r.sendMsgToSession(session, pb.MsgID_TURN_BANKER_RSP, rsp)
		return
	}

	bro := &pb.TurnBankerBro{
		Uid:     p.Uid,
		Confirm: req.Confirm,
	}
	r.sendMsgToAll(pb.MsgID_TURN_BANKER_BRO, bro)

	if req.Confirm {
		r.StopTimer()
		r.onNextRound()
	} else {
		r.refuseBankerList = append(r.refuseBankerList, p.Uid)
		r.onTurnBanker()
	}
}

func (r *NiuNiuRoom) onSetIMMuteReq(session *network.ClientSession, msg proto.Message) {
	p := r.getPlayer(session.GetUserId())
	if p == nil {
		session.CloseNoCallback()
		return
	}

	req := msg.(*pb.SetImMuteReq)
	rsp := &pb.SetImMuteRsp{
		TargetUid: req.TargetUid,
		Muted:     req.Muted,
	}

	for {
		if req.TargetUid == p.Uid {
			rsp.Result = 3
			break
		}

		if req.TargetUid <= 0 {
			rsp.Result = 2
			break
		}

		if r.getPlayer(req.TargetUid) == nil && !roomim.HasPlayerMute(r.voiceMute, p.Uid, req.TargetUid) {
			rsp.Result = 2
			break
		}

		imMuteUids, err := roomim.UpdatePlayerMute(r.roomId, r.config.RoomLast, r.createTime, r.voiceMute, p.Uid, req.TargetUid, req.Muted)
		rsp.ImMuteUids = imMuteUids
		if err != nil {
			logger.Errorf("roomim.UpdatePlayerMute failed, roomId=%v, uid=%v, targetUid=%v, muted=%v, err=%v",
				r.roomId, p.Uid, req.TargetUid, req.Muted, err)
			rsp.Result = 4
		}
		break
	}

	r.sendMsgToSession(session, pb.MsgID_SET_IM_MUTE_RSP, rsp)
}

func (r *NiuNiuRoom) onSendRedPacketReq(session *network.ClientSession, msg proto.Message) {
	p := r.getPlayer(session.GetUserId())
	if p == nil {
		session.CloseNoCallback()
		return
	}

	req := msg.(*pb.SendRedPacketReq)
	rsp := roomcoin.ValidateSendRedPacket(p.Uid, p.RemainGold, req, r.getPlayer(req.Receiver) != nil)

	if rsp.Result != 0 {
		r.sendMsgToSession(session, pb.MsgID_SEND_RED_PACKET_RSP, rsp)
		return
	}

	senderUID := p.Uid
	receiverUID := req.Receiver
	amount := req.Amount

	roomcoin.SendRedPacketAsync(senderUID, req, func(result *pb.SendRedPacketRsp, bro *pb.SendRedPacketBro) {
		defer func() {
			if rec := recover(); rec != nil {
				logger.Errorf("send red packet notify failed, sender=%d, receiver=%d, err=%v", senderUID, receiverUID, rec)
			}
		}()

		r.PutFunc(func() {
			if result.Result != 0 {
				logger.Errorf("send red packet failed, sender=%d, receiver=%d, amount=%d, err=%v", senderUID, receiverUID, amount, result.Msg)
				r.sendMsgTo(senderUID, pb.MsgID_SEND_RED_PACKET_RSP, result)
				return
			}

			r.sendMsgTo(senderUID, pb.MsgID_SEND_RED_PACKET_RSP, result)

			bro := &pb.SendRedPacketBro{
				Sender:   senderUID,
				Receiver: receiverUID,
				Amount:   amount,
			}
			r.sendMsgToAll(pb.MsgID_SEND_RED_PACKET_BRO, bro)
		})
	})
}

func (r *NiuNiuRoom) onBuyInReq(session *network.ClientSession, msg proto.Message) {
	p := r.getPlayer(session.GetUserId())
	if p == nil {
		session.CloseNoCallback()
		return
	}

	req := msg.(*pb.BuyInReq)
	rsp := &pb.BuyInRsp{}
	_ = req
	for {
		if req.Num < r.config.MinBuyIn {
			rsp.Result = 1
			break
		}

		if req.Num > p.StashGold+p.RemainGold {
			rsp.Result = 2
			break
		}

		break
	}

	if rsp.Result != 0 {
		r.sendMsgToSession(session, pb.MsgID_BUY_IN_RSP, rsp)
		return
	}

	p.buyIn(req.Num)
	p.BuyInStart = time.Time{}
	r.DelDelayCall(fmt.Sprintf("buy_in_%v", p.Uid))

	bro := &pb.BuyInBro{
		Num: req.Num,
	}
	rsp.Gold = int32(p.Gold)
	rsp.StashGold = p.StashGold
	rsp.RemainGold = p.RemainGold
	r.sendMsgToAll(pb.MsgID_BUY_IN_BRO, bro)
}

func (r *NiuNiuRoom) onRetrieveReq(session *network.ClientSession, msg proto.Message) {
	p := r.getPlayer(session.GetUserId())
	if p == nil {
		session.CloseNoCallback()
		return
	}

	req := msg.(*pb.RetrieveReq)
	rsp := &pb.RetrieveRsp{}
	for {
		if !p.isSit() {
			rsp.Result = 2
			break
		}
		if p.Gold < float32(req.Num)+float32(r.config.RetrieveGold) {
			rsp.Result = 1
			break
		}

		break
	}

	if rsp.Result != 0 {
		r.sendMsgToSession(session, pb.MsgID_RETRIEVE_RSP, rsp)
		return
	}

	if req.Auto && !p.IsPlay {
		req.Num = int32(p.Gold) - r.config.RetrieveGold
	}

	if req.Auto || req.Num > 0 {
		if !p.IsPlay {
			p.Gold -= float32(req.Num)
			p.StashGold += req.Num
			bro := &pb.RetrieveBro{}
			bro.List = append(bro.List, &pb.RetrieveInfo{
				Uid:       p.Uid,
				Gold:      int32(p.Gold),
				StashGold: p.StashGold,
			})

			r.sendMsgToAll(pb.MsgID_RETRIEVE_BRO, bro)
			rsp.Status = 1
		} else {
			rsp.Status = 2
			r.retrieveList = append(r.retrieveList, &RetrieveInfo{
				Uid: p.Uid,
				Num: req.Num,
			})
		}
	}
	p.AutoRetrieve = req.Auto
	r.sendMsgToSession(session, pb.MsgID_RETRIEVE_RSP, rsp)
}
