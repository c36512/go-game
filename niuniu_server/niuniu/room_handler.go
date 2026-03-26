package niuniu

import (
	"reflect"
	"time"

	"github.com/liangdas/mqantserver/internal/handler"
	"github.com/liangdas/mqantserver/internal/logger"
	"github.com/liangdas/mqantserver/niuniu_server/network"
	"github.com/liangdas/mqantserver/protocol/pb"
	"github.com/liangdas/mqantserver/utils"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

func protoToJson(msg proto.Message) string {
	data, _ := protojson.Marshal(msg)
	return string(data)
}

func jsonToProto(data []byte, msg proto.Message) {
	protojson.Unmarshal(data, msg)
}

type handlerInfo struct {
	handler msgHandler
	msg     proto.Message
}

type msgHandler func(*network.ClientSession, proto.Message)

func (r *NiuNiuRoom) RegistNetMsg() {
	r.registNetMsgHandler(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_JOIN_REQ), &pb.JoinReq{}, r.onJoinReq)
	r.registNetMsgHandler(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_SIT_REQ), &pb.SitReq{}, r.onSitReq)
	r.registNetMsgHandler(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_LEAVE_REQ), &pb.LeaveReq{}, r.onLeaveReq)
	r.registNetMsgHandler(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_READY_REQ), &pb.ReadyReq{}, r.onReadyReq)
	r.registNetMsgHandler(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_BET_REQ), &pb.BetReq{}, r.onBetReq)
	r.registNetMsgHandler(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_ROB_BANKER_REQ), &pb.RobBankerReq{}, r.onRobBankReq)
	r.registNetMsgHandler(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_PEEK_REQ), &pb.PeekReq{}, r.onPeekReq)
	r.registNetMsgHandler(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_SHOW_REQ), &pb.ShowReq{}, r.onShowReq)
	r.registNetMsgHandler(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_BET_PREV_REQ), &pb.BetPrevReq{}, r.onBetPrevReq)
}

func (r *NiuNiuRoom) registNetMsgHandler(mainCmd uint16, subCmd uint16, msg proto.Message, handler msgHandler) {
	r.NetMsgHandler[uint32(mainCmd)<<16|uint32(subCmd)] = &handlerInfo{
		msg:     msg,
		handler: handler,
	}
}

func (r *NiuNiuRoom) onNetMsg(pkt *handler.SessionPacket) {
	sess := pkt.Session.(*network.ClientSession)
	key := uint32(pkt.MainCmd)<<16 | uint32(pkt.SubCmd)
	handler := r.NetMsgHandler[key]
	req := reflect.New(reflect.TypeOf(handler.msg).Elem()).Interface()
	err := proto.Unmarshal(pkt.Body, req.(proto.Message))
	if err != nil {
		r.onOffline(sess.GetUserIdInt64())
		sess.CloseNoCallback()
		return
	}

	handler.handler(sess, req.(proto.Message))
	logger.Infof("RecvFrom User %v:mainCmd=%v,subCmd=%v,bodyLen=%v,handleDuration=%v",
		sess.GetUserId(), pb.ModuleID(pkt.MainCmd), pb.MsgID(pkt.SubCmd),
		len(pkt.Body), time.Now().Sub(pkt.Timestamp))
}

// 玩家进入房间
func (r *NiuNiuRoom) onJoinReq(session *network.ClientSession, msg proto.Message) {
	req := msg.(*pb.JoinReq)
	var player *Player = nil
	var ok bool

	rsp := &pb.JoinRsp{
		Result: 0,
	}
	for {
		if player, ok = r.player[session.GetUserId()]; !ok {
			if len(r.player) >= int(r.config.MaxPlayer) {
				rsp.Result = 1
				break
			}

			initGold := req.Gold
			if initGold <= 0 {
				initGold = 10000
			}
			player = NewPlayer(session.GetUserIdInt64(), initGold)
			r.player[session.GetUserId()] = player
			r.enterPlayer[player.Uid] = struct{}{}
		}
		break
	}

	if rsp.Result != 0 {
		r.sendMsgTo(session.GetUserId(), "NiNiu/OnJoinRsp", pb.MsgID_JOIN_RSP, rsp)
		return
	}

	r.session[session.GetUserId()] = session
	session.SetInterface("room", r)

	player.online()

	bro := &pb.JoinBro{
		Player: player.packPlayer(player.IsShow),
	}
	r.sendMsgExcept(session.GetUserId(), "NiuNiu/OnJoinBro", pb.MsgID_JOIN_BRO, bro)

	rsp.Stage = r.stage
	rsp.Players = r.packAllFor(player)
	rsp.BetHighMark = r.betHighMark
	rsp.NotBetHighMark = r.notBetHighMark
	rsp.StageRemain = int64(r.getStageDuration(r.stage)*1000) - (time.Now().UnixMilli() - r.StageBegin)
	rsp.Config = r.config
	rsp.TotalBet = r.totalBet
	rsp.Banker = r.banker
	r.sendMsgTo(session.GetUserId(), "NiNiu/OnJoinRsp", pb.MsgID_JOIN_RSP, rsp)
}

// 玩家离开房间
func (r *NiuNiuRoom) onLeaveReq(session *network.ClientSession, msg proto.Message) {
	req := msg.(*pb.LeaveReq)
	p := r.getPlayer(session.GetUserIdInt64())
	rsp := &pb.LeaveRsp{}
	if p == nil {
		r.sendMsgTo(session.GetUserId(), "", pb.MsgID_LEAVE_RSP, rsp)
		return
	}

	bro := &pb.LeaveBro{
		Uid: []int64{session.GetUserIdInt64()},
	}

	if req.Status == 1 {
		p.LeaveStatus = 2
		bro.Status = 3
	} else {
		p.LeaveStatus = 1
		bro.Status = 0
	}

	p.offline(r.round)
	//如果玩家不在游戏中，且没有下注，那么通知客户端移除玩家实例
	if !p.IsPlay && len(p.SitBet) == 0 {
		bro.Status = 2
		//玩家主动离开，直接删除，不调用回调
		session.CloseCallback = nil
		r.delPlayer(session.GetUserIdInt64())
	}
	r.sendMsgTo(session.GetUserId(), "", pb.MsgID_LEAVE_RSP, rsp)
	r.sendMsgToAll("NiuNiu/OnLeaveBro", pb.MsgID_LEAVE_BRO, bro)

	r.AddDelayCall(time.Second, session.CloseNoCallback)
}

// 玩家坐下
func (r *NiuNiuRoom) onSitReq(session *network.ClientSession, msg proto.Message) {
	req := msg.(*pb.SitReq)
	p := r.getPlayer(session.GetUserIdInt64())

	var result int32 = 0
	for {
		if p == nil {
			result = 4
			break
		}

		if req.Sit < 1 || req.Sit > r.getMaxSit() {
			result = -1
			break
		}

		if p.Gold < r.config.LowMarkSit {
			result = 2
			break
		}

		if req.Sit > 0 && p.isSit() {
			result = 1
			break
		}

		if !r.isSitFree(req.Sit) {
			result = 3
			break
		}

		break
	}

	rsp := &pb.SitRsp{
		Result: result,
	}
	r.sendMsgTo(session.GetUserId(), "NiuNiu/OnSitRsp", pb.MsgID_SIT_RSP, rsp)

	if result != 0 {
		return
	}

	r.playerSit(p, req.Sit)

	bro := &pb.SitBro{
		Uid: []int64{p.Uid},
		Sit: p.Sit,
	}
	r.sendMsgToAll("NiuNiu/OnSitBro", pb.MsgID_SIT_BRO, bro)

	//如果坐下的玩家大于最低可开始玩家，那么开始游戏，否则如果有玩家坐下后推出，停止计时
	if r.stage == pb.GameStage_STAGE_WAIT_READY {
		if r.getSitNum() >= r.config.MinPlayer {
			r.chooseBanker()
			if r.banker == 0 {
				return
			}
			r.StartTimer(time.Second, r.onNextRound)
		} else {
			r.StopTimer()
		}
	}
}

// 玩家准备
func (r *NiuNiuRoom) onReadyReq(session *network.ClientSession, msg proto.Message) {
	req := msg.(*pb.ReadyReq)
	p := r.getPlayer(session.GetUserIdInt64())
	var result int32 = 0
	for {
		if p == nil {
			result = 4
			break
		}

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
	r.sendMsgTo(session.GetUserId(), "NiuNiu/OnReadyRsp", pb.MsgID_READY_RSP, rsp)

	if result != 0 {
		return
	}

	p.IsReady = req.Ready

	bro := &pb.ReadyBro{
		Uid:   session.GetUserIdInt64(),
		Ready: p.IsReady,
	}
	r.sendMsgToAll("NiuNiu/OnReadyBro", pb.MsgID_READY_BRO, bro)
}

// 玩家下注
func (r *NiuNiuRoom) onBetReq(session *network.ClientSession, msg proto.Message) {
	req := msg.(*pb.BetReq)
	p := r.getPlayer(session.GetUserIdInt64())
	var result int32 = 0
	var sp *Player
	for {
		if p == nil || req.Sit < 1 || req.Sit > r.getMaxSit() {
			result = 1
			break
		}

		if !p.IsPlay {
			result = 2
			break
		}

		if r.stage != pb.GameStage_STAGE_BET {
			result = 2
			break
		}

		if p.Gold-p.TotalBet < req.Bet {
			result = 9
			break
		}

		if !utils.Contains(r.config.Bets, req.Bet) {
			result = 8
			break
		}

		if !r.config.OuterBet && !p.isSit() {
			result = 3
			break
		}

		if p.isSit() && req.Sit != p.Sit {
			result = 4
			break
		}

		sp = r.getSitPlayer(req.Sit)
		if sp == nil {
			result = 5
			break
		}

		//庄家不能下注
		if r.banker == p.Uid {
			result = 6
			break
		}

		if len(p.SitBet) > 0 && req.Bet > r.betHighMark {
			result = 7
			break
		}

		if len(p.SitBet) == 0 && p.isSit() && req.Bet > r.notBetHighMark {
			result = 7
			break
		}

		break
	}

	rsp := &pb.BetRsp{
		Result: result,
	}
	r.sendMsgTo(session.GetUserId(), "NiuNiu/OnBetRsp", pb.MsgID_BET_RSP, rsp)

	if result != 0 {
		return
	}

	p.setSitBet(req.Sit, req.Bet, sp.Uid)
	r.totalBet[req.Sit] += req.Bet
	r.betHighMark, r.notBetHighMark = r.getHighMarkBet()

	bro := &pb.BetBro{
		List: []*pb.BetInfo{
			&pb.BetInfo{
				Uid:      session.GetUserIdInt64(),
				Sit:      req.Sit,
				Bet:      req.Bet,
				XianBet:  sp.getSitBet(req.Sit),
				TotalBet: r.totalBet[req.Sit],
				Gold:     p.Gold - p.TotalBet,
			},
		},
		BetHighMark:    r.betHighMark,
		NotBetHighMark: r.notBetHighMark,
	}
	r.sendMsgToAll("NiuNiu/OnBetBro", pb.MsgID_BET_BRO, bro)
}

// 玩家下注
func (r *NiuNiuRoom) onBetPrevReq(session *network.ClientSession, msg proto.Message) {
	p := r.getPlayer(session.GetUserIdInt64())

	var result int32 = 0
	for {
		if p == nil {
			result = 1
			break
		}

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
		break
	}

	rsp := &pb.BetPrevRsp{
		Result: result,
	}
	r.sendMsgTo(session.GetUserId(), "NiuNiu/OnBetPrevRsp", pb.MsgID_BET_PREV_RSP, rsp)

	if result != 0 {
		return
	}

	betList := make([]*pb.BetInfo, 0)
	flag := true
	var totalBet int32
	for k, v := range p.PreSitBet {
		totalBet += v.bet
		sp := r.getSitPlayer(k)
		if sp == nil || sp.Uid != v.uid || p.Uid == r.banker || p.Gold < totalBet {
			flag = false
			break
		}
	}

	if !flag {
		rsp := &pb.BetPrevRsp{
			Result: 6,
		}
		r.sendMsgTo(session.GetUserId(), "NiuNiu/OnBetPrevRsp", pb.MsgID_BET_PREV_RSP, rsp)
		return
	}

	for k, v := range p.PreSitBet {
		sp := r.getSitPlayer(k)
		r.totalBet[k] += v.bet
		p.setSitBet(k, v.bet, v.uid)

		//该座位下玩家自己投注的数量
		betList = append(betList, &pb.BetInfo{
			Sit:      k,
			Bet:      v.bet,
			XianBet:  sp.getSitBet(k),
			TotalBet: r.totalBet[k],
			Uid:      p.Uid,
			Gold:     p.Gold - p.TotalBet,
		})
	}

	r.betHighMark, r.notBetHighMark = r.getHighMarkBet()

	bro := &pb.BetBro{
		List:           betList,
		BetHighMark:    r.betHighMark,
		NotBetHighMark: r.notBetHighMark,
	}
	r.sendMsgToAll("NiuNiu/OnBetListBro", pb.MsgID_BET_BRO, bro)
}

// 玩家抢庄
func (r *NiuNiuRoom) onRobBankReq(session *network.ClientSession, _ proto.Message) {
	p := r.getPlayer(session.GetUserIdInt64())
	var result int32 = 0
	for {
		if p == nil {
			result = 1
			break
		}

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

	r.sendMsgTo(session.GetUserId(), "NiuNiu/OnRobBankerRsp", pb.MsgID_ROB_BANKER_RSP, rsp)
	return
}

// 搓牌
func (r *NiuNiuRoom) onPeekReq(session *network.ClientSession, msg proto.Message) {
	req := msg.(*pb.PeekReq)
	p := r.getPlayer(session.GetUserIdInt64())
	var result int32 = 0
	for {
		if p == nil {
			result = 1
			break
		}

		if r.stage != pb.GameStage_STAGE_PEEK {
			result = 2
			break
		}

		if len(p.SitBet) == 0 && p.Uid != r.banker {
			result = 3
			break
		}

		break
	}

	rsp := &pb.PeekRsp{
		Result: result,
	}

	if result != 0 {
		r.sendMsgTo(session.GetUserId(), "NiuNiu/OnPeekRsp", pb.MsgID_PEEK_RSP, rsp)
		return
	}

	if p.Uid == r.banker {
		req.Sit = p.Sit
	} else if req.Sit <= 0 {
		req.Sit = p.getMaxBetSit()
	}

	sp := r.getSitPlayer(req.Sit)
	sp.calcNiuType()

	rsp.HandResult = &pb.HandResult{
		Type:       pb.NiuType(sp.NiuType),
		Multiplier: r.getNiuTypeMultiply(sp.NiuType),
		SortedCard: &pb.HandCards{
			Cards: sp.packCard(),
		},
	}
	r.sendMsgTo(session.GetUserId(), "NiuNiu/OnPeekRsp", pb.MsgID_PEEK_RSP, rsp)

	bro := &pb.PeekBro{
		Uid: p.Uid,
		Sit: sp.Sit,
	}

	r.sendMsgToAll("NiuNiu/OnPeekBro", pb.MsgID_PEEK_BRO, bro)
}

func (r *NiuNiuRoom) onShowReq(session *network.ClientSession, _ proto.Message) {
	p := r.getPlayer(session.GetUserIdInt64())
	var result int32 = 0
	for {
		if p == nil {
			result = 1
			break
		}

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
	r.sendMsgTo(session.GetUserId(), "NiuNiu/OnShowRsp", pb.MsgID_SHOW_RSP, rsp)

	if result != 0 {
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

	r.sendMsgToAll("NiuNiu/OnShowBro", pb.MsgID_SHOW_BRO, bro)

	if r.isAllShow() {
		r.StartTimer(time.Second, r.onSettle)
	}
}
