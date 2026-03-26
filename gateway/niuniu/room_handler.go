package niuniu

import (
	"reflect"
	"slices"
	"time"

	"github.com/liangdas/mqantserver/gateway/network"
	"github.com/liangdas/mqantserver/internal/logger"
	"github.com/liangdas/mqantserver/protocol/pb"
	"github.com/liangdas/mqantserver/utils"
	"github.com/spf13/viper"
	"go.uber.org/zap/zapcore"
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
	r.registNetMsgHandler(uint16(pb.ModuleID_MODULE_NIUNIU), uint16(pb.MsgID_KEEP_SIT_REQ), &pb.KeepSitReq{}, r.onKeepSitReq)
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
		r.onOffline(pkt.Session.GetUserIdInt64())
		pkt.Session.CloseNoCallback()
		return
	}

	handler.handler(pkt.Session, req.(proto.Message))
	if logger.Enabled(zapcore.DebugLevel) {
		logger.Debugf("RecvFrom User %v:mainCmd=%v,subCmd=%v,data=%v,handleDuration=%v",
			pkt.Session.GetUserId(), pb.ModuleID(pkt.MainCmd), pb.MsgID(pkt.SubCmd),
			protoToJson(req.(proto.Message)), time.Now().Sub(pkt.Timestamp))
	}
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
		if p, ok = r.player[session.GetUserIdInt64()]; !ok {
			if len(r.player) >= int(r.config.MaxPlayer) {
				rsp.Result = 1
				break
			}

			initGold := req.Gold
			if initGold <= 0 {
				initGold = 10000
			}
			p = NewPlayer(session.GetUserIdInt64(), float32(initGold))
			r.player[p.Uid] = p
			r.enterPlayer[p.Uid] = struct{}{}
		}
		break
	}

	if rsp.Result != 0 {
		r.sendMsgTo(p.Uid, "NiNiu/OnJoinRsp", pb.MsgID_JOIN_RSP, rsp)
		return
	}

	r.session[p.Uid] = session
	session.SetInterface("room", r)

	p.online()

	bro := &pb.JoinBro{
		Player: p.packPlayer(p.IsShow),
	}
	r.sendMsgExcept(p.Uid, "NiuNiu/OnJoinBro", pb.MsgID_JOIN_BRO, bro)

	rsp.Stage = r.stage
	rsp.Players = r.packAllFor(p)
	rsp.BetHighMark = r.betHighMark
	rsp.NotBetHighMark = r.notBetHighMark
	rsp.StageRemain = r.getStageDuration(r.stage) - int32(time.Now().Sub(r.StageBegin).Seconds())
	rsp.Config = r.config
	rsp.TotalBet = r.totalBet
	rsp.Banker = r.banker
	rsp.SettleInfo = r.settleInfo
	rsp.IsMidStand = utils.Contains(r.midStand, p.Uid)
	r.sendMsgTo(p.Uid, "NiNiu/OnJoinRsp", pb.MsgID_JOIN_RSP, rsp)
}

// 玩家离开房间
func (r *NiuNiuRoom) onLeaveReq(session *network.ClientSession, msg proto.Message) {
	//req := msg.(*pb.LeaveReq)
	p := r.getPlayer(session.GetUserIdInt64())
	rsp := &pb.LeaveRsp{}
	if p == nil {
		session.CloseNoCallback()
		return
	}

	bro := &pb.LeaveBro{
		Uid:    []int64{session.GetUserIdInt64()},
		Status: 0,
	}

	p.LeaveStatus = 1
	bro.Status = 0

	p.offline(r.round)
	//如果玩家不在游戏中，且没有下注和留座，那么通知客户端移除玩家实例
	if !p.IsPlay && (len(p.SitBet) == 0 && !p.isKeepSit()) {
		bro.Status = 2
	}
	r.sendMsgTo(p.Uid, "NiNiu/OnLeaveRsp", pb.MsgID_LEAVE_RSP, rsp)
	r.sendMsgToAll("NiuNiu/OnLeaveBro", pb.MsgID_LEAVE_BRO, bro)
	if bro.Status == 2 {
		//玩家主动离开，直接删除，不调用回调
		session.CloseCallback = nil
		r.delPlayer(session.GetUserIdInt64())
	}
	//r.AddDelayCall("leave", time.Second, session.CloseNoCallback)
}

// 玩家坐下
func (r *NiuNiuRoom) onSitReq(session *network.ClientSession, msg proto.Message) {
	req := msg.(*pb.SitReq)
	p := r.getPlayer(session.GetUserIdInt64())
	isMidStand := utils.Contains(r.midStand, p.Uid)

	var result int32 = 0
	for {
		if p == nil {
			session.CloseNoCallback()
			break
		}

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

		break
	}

	rsp := &pb.SitRsp{
		Result: result,
	}

	if result != 0 {
		r.sendMsgTo(p.Uid, "NiuNiu/OnSitRsp", pb.MsgID_SIT_RSP, rsp)
		return
	}

	if p.isKeepSit() {
		tag := p.getKeepSitTag()
		p.KeepSitStart = time.Time{}
		r.DelDelayCall(tag)
	}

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
				Uid: []int64{p.Uid},
				Sit: p.Sit,
			}
			r.sendMsgToAll("NiuNiu/OnSitBro", pb.MsgID_SIT_BRO, bro)
		}
	}
	r.sendMsgTo(p.Uid, "NiuNiu/OnSitRsp", pb.MsgID_SIT_RSP, rsp)
}

// 玩家坐下
func (r *NiuNiuRoom) onKeepSitReq(session *network.ClientSession, msg proto.Message) {
	req := msg.(*pb.KeepSitReq)
	p := r.getPlayer(session.GetUserIdInt64())
	uid := p.Uid

	var result int32 = 0
	for {
		if p == nil {
			result = -1
			break
		}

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
		r.sendMsgTo(p.Uid, "NiuNiu/OnKeepSitRsp", pb.MsgID_KEEP_SIT_RSP, rsp)
		return
	}

	bro := &pb.KeepSitBro{
		Uid: p.Uid,
	}

	tag := p.getKeepSitTag()
	if req.IsStand {
		p.KeepSitStart = time.Now()
		bro.TimeRemain = viper.GetInt32("game.keep_sit_time")
		r.AddDelayCall(tag, time.Duration(bro.TimeRemain)*time.Second, func() {
			p := r.getPlayer(uid)
			if p == nil {
				return
			}

			p.KeepSitStart = time.Time{}
			r.playerSit(p, 0)
			sitBro := &pb.SitBro{
				Uid: []int64{p.Uid},
				Sit: p.Sit,
			}
			r.sendMsgToAll("NiuNiu/OnSitBro", pb.MsgID_SIT_BRO, sitBro)
		})
	} else {
		p.KeepSitStart = time.Time{}
		bro.TimeRemain = -1
		r.DelDelayCall(tag)
	}
	r.sendMsgToAll("NiuNiu/OnKeepSitBro", pb.MsgID_KEEP_SIT_BRO, bro)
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
	r.sendMsgTo(p.Uid, "NiuNiu/OnReadyRsp", pb.MsgID_READY_RSP, rsp)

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
		//座位号错误
		if p == nil || req.Sit < 1 || req.Sit > r.getMaxSit() {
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

		//下注额度错误
		if !utils.Contains(r.config.Bets, req.Bet) {
			result = 8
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
	r.sendMsgTo(p.Uid, "NiuNiu/OnBetRsp", pb.MsgID_BET_RSP, rsp)

	if result != 0 {
		return
	}

	r.addBet(req.Sit, p.Uid)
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
				Gold:     p.Gold - float32(p.TotalBet),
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
	r.sendMsgTo(p.Uid, "NiuNiu/OnBetPrevRsp", pb.MsgID_BET_PREV_RSP, rsp)

	if result != 0 {
		return
	}

	betList := make([]*pb.BetInfo, 0)
	for k, v := range p.PreSitBet {
		sp := r.getSitPlayer(k)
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

	r.sendMsgTo(p.Uid, "NiuNiu/OnRobBankerRsp", pb.MsgID_ROB_BANKER_RSP, rsp)
	return
}

// 搓牌
func (r *NiuNiuRoom) onPeekReq(session *network.ClientSession, msg proto.Message) {
	req := msg.(*pb.PeekReq)
	p := r.getPlayer(session.GetUserIdInt64())
	var sp *Player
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
		r.sendMsgTo(p.Uid, "NiuNiu/OnPeekRsp", pb.MsgID_PEEK_RSP, rsp)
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
	r.sendMsgTo(p.Uid, "NiuNiu/OnPeekRsp", pb.MsgID_PEEK_RSP, rsp)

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
	r.sendMsgTo(p.Uid, "NiuNiu/OnShowRsp", pb.MsgID_SHOW_RSP, rsp)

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

	r.sendMsgToAll("NiuNiu/OnShowBro", pb.MsgID_SHOW_BRO, bro)

	if r.isAllShow() {
		r.StartTimer(time.Second, r.onSettle)
	}
}
