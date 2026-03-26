package niuniu

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math/big"
	"runtime"
	"slices"
	"time"

	"github.com/liangdas/mqant/log"
	"github.com/liangdas/mqantserver/gateway/common"
	"github.com/liangdas/mqantserver/gateway/network"
	roomim "github.com/liangdas/mqantserver/gateway/niuniu/room/im"
	"github.com/liangdas/mqantserver/internal/logger"
	"github.com/liangdas/mqantserver/internal/model"
	"github.com/liangdas/mqantserver/protocol/pb"
	"github.com/liangdas/mqantserver/utils"
	"github.com/spf13/viper"
)

const MAX_SIT = 4

const NIUNIU_GAMEID = 102

const (
	ROOM_STATUS_STOP    int32 = 1
	ROOM_STATUS_RUN     int32 = 2
	ROOM_STATUS_DISMISS int32 = 3
)

var stageDuration = map[pb.GameStage]int32{
	//准备阶段没有计时器，等待条件满足才会继续进行
	pb.GameStage_STAGE_WAIT_READY: 0,
	pb.GameStage_STAGE_NEXT_ROUND: 4,
	pb.GameStage_STAGE_BET:        10,
	pb.GameStage_STAGE_DEAL:       5,
	//pb.GameStage_STAGE_ROB_BANKER: 10,
	//pb.GameStage_STAGE_DEAL_2:     10,
	pb.GameStage_STAGE_PEEK:        5,
	pb.GameStage_STAGE_SETTLEMENT:  5,
	pb.GameStage_STAGE_TURN_BANKER: 5,
}

type RetrieveInfo struct {
	Uid int64
	Num int32
}

type NiuNiuRoom struct {
	BaseRoom
	player           map[int64]*Player
	sitPlayer        map[int64]*Player
	config           *pb.GameConfig
	stage            pb.GameStage
	totalBet         map[int32]int32 //每个座位的总投注
	banker           int64           //庄家
	cards            []Card
	cardPos          int
	round            int32
	bankerRound      int32 //当前玩家坐庄了多少局
	betHighMark      int32 //下注过的玩家限红
	notBetHighMark   int32 //没下注过的玩家限红
	enterPlayer      []*model.BasePlayer
	StageBegin       time.Time //当前阶段开始的时间
	NetMsgHandler    map[uint32]*handlerInfo
	createTime       time.Time
	roundStartTime   time.Time
	bankerSit        int32 // 庄家的座位号
	dispatchCard     *pb.CardDispatchReq
	sitBet           map[int32][]int64
	voiceMute        map[int64]map[int64]struct{}
	settleInfo       []*pb.SettleInfo
	midStand         []int64         //中途站起的玩家
	keepSit          []int64         //离桌留座的玩家
	retrieveList     []*RetrieveInfo //撤码的玩家
	clubID           int32
	refuseBankerList []int64            //记录所有拒绝当庄的玩家
	needCleanup      bool               //是否需要清理上一局数据
	Expressions      []*model.ChatModel //表情消耗的金币
}

func NewNiuNiuRoom(roomId string) *NiuNiuRoom {
	room := &NiuNiuRoom{
		BaseRoom: BaseRoom{
			stoped:      false,
			functions:   make(map[string]interface{}),
			session:     make(map[int64]*network.ClientSession),
			MsgChan:     make(chan func(), 16),
			NetPktChan:  make(chan *network.SessionPacket, 256),
			OfflineChan: make(chan int64, 16),
			DelayCalls:  make([]*DelayCallInfo, 0),
			roomId:      roomId,
			name:        roomId,
		},
		player:        map[int64]*Player{},
		sitPlayer:     map[int64]*Player{},
		round:         0,
		stage:         pb.GameStage_STAGE_WAIT_READY,
		enterPlayer:   make([]*model.BasePlayer, 0),
		NetMsgHandler: make(map[uint32]*handlerInfo),
		StageBegin:    time.Now(),
		totalBet:      make(map[int32]int32),
		sitBet:        make(map[int32][]int64),
		voiceMute:     make(map[int64]map[int64]struct{}),
		midStand:      make([]int64, 0),
		keepSit:       make([]int64, 0),
		createTime:    time.Now(),
		clubID:        17,
		retrieveList:  make([]*RetrieveInfo, 0),
	}
	room.cards = make([]Card, 0, 52)
	room.initCards()
	room.RegistNetMsg()
	return room
}

func (r *NiuNiuRoom) getFreeSit() int32 {
	var sit int32 = 1
	for ; sit <= r.getMaxSit(); sit++ {
		p := r.getSitPlayer(sit)
		if p == nil {
			return sit
		}
	}

	return -1
}

func (r *NiuNiuRoom) findEnterPlayer(uid int64) *model.BasePlayer {
	index, found := slices.BinarySearchFunc(
		r.enterPlayer,
		int32(uid),
		func(p *model.BasePlayer, uid int32) int {
			return int(p.Uid - uid)
		},
	)

	if found {
		return r.enterPlayer[index]
	}

	return nil
}

func (r *NiuNiuRoom) getMaxSit() int32 {
	if r.config.MaxSit > 0 {
		return r.config.MaxSit
	}

	return MAX_SIT
}

func (r *NiuNiuRoom) isAllShow() bool {
	for _, v := range r.sitPlayer {
		if v.IsXian && !v.IsShow {
			return false
		}
	}

	return true
}

func (r *NiuNiuRoom) delPlayer(uid int64) {
	delete(r.player, uid)
	delete(r.sitPlayer, uid)
	delete(r.session, uid)

	network.PutJob(func() {
		r.DeleteUserGame(int32(uid))
	})
}

func (r *NiuNiuRoom) onOffline(uid int64) {
	p := r.getPlayer(uid)
	if p == nil {
		return
	}

	delete(r.session, uid)
	p.offline(r.round)

	//通知其它玩家掉线
	bro := &pb.LeaveBro{
		Uid:    []int64{uid},
		Status: 1,
	}
	r.sendMsgToAll(pb.MsgID_LEAVE_BRO, bro)
}

// 如果庄家赢，返回true
func (r *NiuNiuRoom) compareNiuType(banker *Player, custom *Player) bool {
	if banker.NiuType > custom.NiuType {
		return true
	} else if banker.NiuType < custom.NiuType {
		return false
	} else {
		if CompareSameNiuType(banker.Cards, custom.Cards, banker.NiuType) >= 0 {
			return true
		} else {
			return false
		}
	}
}

func (r *NiuNiuRoom) getNiuTypeMultiply(niuType NiuType) float32 {
	if niuType >= NIU_NONE && niuType <= NIU_6 {
		return 1 //r.config.Multiple[1]
	} else if niuType >= NIU_7 && niuType <= NIU_8 {
		return 2 //r.config.Multiple[2]
	} else if niuType == NIU_9 {
		return 3 //r.config.Multiple[3]
	} else if niuType == BOMB {
		return 4 //r.config.Multiple[4]
	} else if niuType == NIU_NIU || niuType == FIVE_FLOWER || niuType == FIVE_SMALL {
		return 5 //r.config.Multiple[5]
	}

	return 1 //r.config.Multiple[0]
}

func (r *NiuNiuRoom) getStageDuration(stage pb.GameStage) int32 {
	return stageDuration[stage]
}

func (r *NiuNiuRoom) initCards() {
	for suit := DIAMOND; suit <= SPADE; suit++ {
		for rank := A; rank <= K; rank++ {
			r.cards = append(r.cards, Card{
				Suit: suit,
				Rank: rank,
			})
		}
	}
}

func (r *NiuNiuRoom) shuffleCards() {
	r.cardPos = 0
	for i := len(r.cards) - 1; i > 0; i-- {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		j := n.Int64()
		r.cards[i], r.cards[j] = r.cards[j], r.cards[i]
	}
}

// 获取坐下的玩家，不包括离桌留座的
func (r *NiuNiuRoom) getSitNum() (num int32) {
	for _, p := range r.sitPlayer {
		if !p.isKeepSit() {
			num++
		}
	}

	return
}

// 获取被占用的座位，包括离桌留座的
func (r *NiuNiuRoom) getUseSit() int {
	return len(r.sitPlayer)
}

// 返回下注总额以及没有下注的闲家数
func (r *NiuNiuRoom) getBetNum() (int32, int32) {
	var totalBet int32
	var notBetNum int32
	for _, v := range r.totalBet {
		totalBet += v
	}

	for _, p := range r.sitPlayer {
		if len(p.SitBet) == 0 && p.IsXian && p.Uid != r.banker {
			notBetNum++
			continue
		}
	}

	return totalBet, notBetNum
}

// 获取还没有下注的闲家可以下注的最大额度（为还没有下注的闲家预留 底注×未下注玩家数×最大倍数）
// 返回下注过的玩家可以下注的最大额度,没有下注过的闲家可以下注的最大额度
func (r *NiuNiuRoom) getHighMarkBet() (int32, int32) {
	betCount, notBetNum := r.getBetNum()
	var maxMultiply float32 = r.getNiuTypeMultiply(FIVE_SMALL)
	keepBet := maxMultiply * float32(betCount)
	banker := r.getPlayer(r.banker)
	remain := int32((float32(banker.Gold) - keepBet) / maxMultiply)
	if notBetNum == 0 {
		return remain, remain
	} else {
		return remain - notBetNum*r.config.LowBet, remain - (notBetNum-1)*r.config.LowBet
	}
}

func (r *NiuNiuRoom) chooseFirstBanker() {
	if r.banker != 0 {
		return
	}
	var total float32
	for _, p := range r.sitPlayer {
		if p.isKeepSit() {
			continue
		}
		if p.isSit() && p.Gold >= float32(r.config.BankerGold) {
			total += p.Gold
		}
	}

	if total == 0 {
		return
	}

	n, _ := rand.Int(rand.Reader, big.NewInt(int64(total)))
	val := int(n.Int64())
	for _, p := range r.sitPlayer {
		if p.isKeepSit() {
			continue
		}
		if p.isSit() && p.Gold >= float32(r.config.BankerGold) {
			val -= int(p.Gold)
		}

		if val < 0 {
			r.changeBanker(p.Uid, p.Sit)
			break
		}
	}
}

func (r *NiuNiuRoom) changeBanker(banker int64, sit int32) {
	r.banker = banker
	r.bankerRound = 0
	r.bankerSit = sit
}

// 返回是否已经换庄
func (r *NiuNiuRoom) chooseBanker() bool {
	if r.config.BankerMode != pb.GameMode_MODE_TURN_BANKER {
		return false
	}

	if r.banker == 0 {
		r.chooseFirstBanker()
		return true
	}

	needChange := false
	for {
		if utils.Contains(r.refuseBankerList, r.banker) {
			needChange = true
			break
		}

		banker := r.getPlayer(r.banker)
		if banker == nil || banker.isKeepSit() || !banker.isSit() {
			needChange = true
			break
		}

		if banker.Gold < float32(r.config.BankerGold) {
			needChange = true
			break
		}

		if r.bankerRound >= r.config.MaxTurnRound {
			needChange = true
			break
		}

		break
	}

	if !needChange {
		return false
	}

	r.banker = 0
	for sit := 0; sit < int(r.getMaxSit()); sit++ {
		p := r.getSitPlayer((r.bankerSit+int32(sit))%r.getMaxSit() + 1)
		if p == nil {
			continue
		}

		if utils.Contains(r.refuseBankerList, p.Uid) {
			continue
		}

		if p.isKeepSit() || p.Gold < float32(r.config.BankerGold) {
			continue
		}

		if utils.Contains(r.refuseBankerList, r.banker) {
			continue
		}
		r.changeBanker(p.Uid, p.Sit)
		break
	}

	return true
}

func (r *NiuNiuRoom) playerSit(p *Player, sit int32) {
	p.Sit = sit
	if sit == 0 {
		delete(r.sitPlayer, p.Uid)
	} else {
		r.sitPlayer[p.Uid] = p
	}

	//logger.Errorf("roomId=%v,useSit=%v", r.roomId, r.getUseSit())
	r.UpdateRoomInRedis(map[string]interface{}{
		"useSit": r.getUseSit(),
	})
}

// 没有庄家会重新进入这个阶段
func (r *NiuNiuRoom) onWait(allStandup bool) {
	if r.stage == pb.GameStage_STAGE_WAIT_READY {
		return
	}
	r.refuseBankerList = []int64{}
	r.banker = 0
	if allStandup {
		standups := make([]int64, 0, r.getMaxSit())
		for _, p := range r.sitPlayer {
			standups = append(standups, p.Uid)
			p.Sit = 0
		}

		clear(r.sitPlayer)

		if len(standups) > 0 {
			sitBro := &pb.SitBro{
				Uid:    standups,
				Sit:    0,
				Reason: 2,
			}
			r.sendMsgToAll(pb.MsgID_SIT_BRO, sitBro)
			r.UpdateRoomInRedis(map[string]interface{}{
				"useSit": len(r.sitPlayer),
			})
		}
	}

	r.updateRoomStage(pb.GameStage_STAGE_WAIT_READY)
	r.updateDbStatus(ROOM_STATUS_STOP)
}

func (r *NiuNiuRoom) dismiss() {
	r.updateRoomStage(pb.GameStage_STAGE_DISMISS)
	roomMgr.dismiss(r.roomId)

	r.AddDelayCall("dismiss_room", time.Second, func() {
		for _, s := range r.session {
			s.CloseNoCallback()
		}
		r.Stop()
	})
	r.updateDbStatus(ROOM_STATUS_DISMISS)
}

func (r *NiuNiuRoom) onPlayerKeepSit(p *Player) {
	tag := p.getKeepSitTag()
	p.KeepSitStart = time.Now()
	r.AddDelayCall(tag, time.Duration(viper.GetInt32("game.keep_sit_time"))*time.Second, func() {
		p := r.getPlayer(p.Uid)
		if p == nil {
			return
		}

		p.KeepSitStart = time.Time{}
		r.playerSit(p, 0)
		sitBro := &pb.SitBro{
			Uid: []int64{p.Uid},
			Sit: p.Sit,
		}
		r.sendMsgToAll(pb.MsgID_SIT_BRO, sitBro)
	})
}

// 清理上一局状态
func (r *NiuNiuRoom) onClearPrevRound() {
	if !r.needCleanup {
		return
	}

	now := time.Now()
	if now.After(r.createTime.Add(time.Duration(r.config.RoomLast) * time.Minute)) {
		r.dismiss()
		return
	}

	standups := make([]int64, 0)
	leaves := make([]int64, 0)
	for _, v := range r.player {
		v.Cards = []Card{}
		v.IsShow = false
		v.PreSitBet = v.SitBet
		v.SitBet = map[int32]*BetInfo{}
		v.NiuType = NIU_INVALID
		v.TotalBet = 0
		v.IsPlay = false
		v.IsXian = false
		v.RoundBuyIn = 0
		if v.Gold < float32(r.config.LowMarkSit) {
			r.playerSit(v, 0)
			standups = append(standups, v.Uid)
		}
		if utils.Contains(r.midStand, v.Uid) {
			r.playerSit(v, 0)
		}
		if v.LeaveStatus == 1 || (v.OfflineRound > 0 && r.round-v.OfflineRound > 1) {
			leaves = append(leaves, v.Uid)
		}
	}

	r.settleInfo = nil
	clear(r.totalBet)
	clear(r.sitBet)

	if len(standups) > 0 {
		sitBro := &pb.SitBro{
			Uid:    standups,
			Sit:    0,
			Reason: 1,
		}
		r.sendMsgToAll(pb.MsgID_SIT_BRO, sitBro)
	}

	if len(r.midStand) > 0 {
		sitBro := &pb.SitBro{
			Uid:    r.midStand,
			Sit:    0,
			Reason: 3,
		}
		r.sendMsgToAll(pb.MsgID_SIT_BRO, sitBro)
		r.midStand = []int64{}
	}

	//广播离开的玩家
	leaveBro := &pb.LeaveBro{
		Status: 2,
	}
	for _, v := range leaves {
		r.delPlayer(v)
		leaveBro.Uid = append(leaveBro.Uid, v)
	}
	if len(leaves) > 0 {
		r.sendMsgToAll(pb.MsgID_LEAVE_BRO, leaveBro)
	}

	if len(r.keepSit) > 0 {
		bro := &pb.KeepSitBro{
			Uid:        r.keepSit,
			TimeRemain: viper.GetInt32("game.keep_sit_time"),
		}
		for _, uid := range r.keepSit {
			p := r.getPlayer(uid)
			if p == nil || !p.isSit() {
				continue
			}
			r.onPlayerKeepSit(p)
		}
		r.sendMsgToAll(pb.MsgID_KEEP_SIT_BRO, bro)
		r.keepSit = []int64{}
	}

	bro := &pb.RetrieveBro{}
	not := &pb.RetrieveFailNot{
		Status: 1,
	}
	for _, p := range r.sitPlayer {
		if !p.AutoRetrieve {
			continue
		}

		if p.Gold < float32(r.config.RetrieveGold) {
			r.sendMsgTo(p.Uid, pb.MsgID_RETRIEVE_NOT, not)
			continue
		}

		r.retrieveList = append(r.retrieveList, &RetrieveInfo{
			Uid: p.Uid,
			Num: int32(p.Gold) - r.config.RetrieveGold,
		})
	}
	if len(r.retrieveList) > 0 {
		not.Status = 2
		for _, v := range r.retrieveList {
			p := r.getPlayer(v.Uid)
			if p == nil || !p.isSit() {
				continue
			}
			if p.Gold < float32(r.config.RetrieveGold)+float32(v.Num) {
				r.sendMsgTo(p.Uid, pb.MsgID_RETRIEVE_NOT, not)
				continue
			}

			p.retrive(v.Num)
			bro.List = append(bro.List, &pb.RetrieveInfo{
				Uid:       p.Uid,
				StashGold: p.StashGold,
			})
		}
	}
	r.retrieveList = []*RetrieveInfo{}

	r.needCleanup = false
}

// 开始轮庄阶段
func (r *NiuNiuRoom) onTurnBanker() {
	r.StopTimer()
	r.onClearPrevRound()

	if r.getSitNum() < r.config.MinPlayer {
		r.onWait(false)
		return
	}

	isChange := r.chooseBanker()
	if r.banker == 0 {
		logger.Infof("Banker Invalid:RoomID=%v", r.roomId)
		r.onWait(true)
		return
	}

	if !isChange {
		r.onNextRound()
		return
	}

	bro := &pb.TurnBankerChooseBro{
		Uid: r.banker,
	}
	r.sendMsgToAll(pb.MsgID_TURN_BANKER_CHOOSE_BRO, bro)

	d := r.updateRoomStage(pb.GameStage_STAGE_TURN_BANKER)
	r.StartTimer(d, func() {
		if r.getSitNum() < r.config.MinPlayer {
			r.onWait(false)
			return
		}

		bro := &pb.TurnBankerBro{
			Uid:     r.banker,
			Confirm: true,
		}
		r.sendMsgToAll(pb.MsgID_TURN_BANKER_BRO, bro)
		r.onNextRound()
	})
}

// 下一局开始，清理本局数据
func (r *NiuNiuRoom) onNextRound() {
	r.refuseBankerList = []int64{}
	r.shuffleCards()
	r.round++
	r.bankerRound++
	r.roundStartTime = time.Now()

	msg := &pb.NextRoundBro{
		Round:          r.round,
		Banker:         r.banker,
		BetHighMark:    r.betHighMark,
		NotBetHighMark: r.notBetHighMark,
	}

	r.sendMsgToAll(pb.MsgID_NEXTROUND_BRO, msg)
	d := r.updateRoomStage(pb.GameStage_STAGE_NEXT_ROUND)
	r.updateDbStatus(ROOM_STATUS_RUN)
	r.StartTimer(d, r.onBet)
	r.needCleanup = true
}

// 进入下注阶段
func (r *NiuNiuRoom) onBet() {
	for _, p := range r.player {
		if p.isKeepSit() || p.isBuyIn() {
			continue
		}

		p.IsXian = p.isSit()
		p.IsPlay = true
	}

	r.betHighMark, r.notBetHighMark = r.getHighMarkBet()
	d := r.updateRoomStage(pb.GameStage_STAGE_BET)
	r.StartTimer(d, r.onHandCard)
}

// 更新房间状态
func (r *NiuNiuRoom) updateRoomStage(stage pb.GameStage) time.Duration {
	d := r.getStageDuration(stage)
	r.stage = stage
	bro := &pb.RoundStatusBro{
		Stage:     stage,
		Countdown: d,
	}

	logger.Infof("RoomID:%v, Stage=%v", r.roomId, r.stage)
	r.StageBegin = time.Now()
	r.sendMsgToAll(pb.MsgID_ROUND_STATUS_BRO, bro)
	return time.Second * time.Duration(d)
}

func (r *NiuNiuRoom) updateWaitReadyStatus() {
	if r.stage != pb.GameStage_STAGE_WAIT_READY {
		return
	}

	//如果坐下的玩家大于最低可开始玩家，那么开始游戏，否则如果有玩家坐下后推出，停止计时
	if r.getSitNum() < r.config.MinPlayer {
		return
	}

	r.onTurnBanker()
}

// 发牌并且广播给玩家
func (r *NiuNiuRoom) handCard(num int) {
	//可验证发牌
	playerCards := make(map[int32]*pb.HandCards)
	maxSit := int(r.getMaxSit())
	for i := 1; i <= num; i++ {
		for sit := 0; sit < maxSit; sit++ {
			p := r.getSitPlayer(int32(sit%maxSit + 1))
			if p == nil || !p.IsPlay {
				continue
			}

			var cardDispatch *pb.DealNot
			if r.dispatchCard != nil {
				for _, v := range r.dispatchCard.UserCard {
					if v.Uid == p.Uid {
						cardDispatch = v
						break
					}
				}
			}

			var cards *pb.HandCards
			var ok bool
			if cards, ok = playerCards[p.Sit]; !ok {
				cards = &pb.HandCards{}
				playerCards[p.Sit] = cards
			}

			if cardDispatch != nil && len(p.Cards) < len(cardDispatch.Cards.Cards) {
				tmp := cardDispatch.Cards.Cards[len(p.Cards)]
				p.Cards = append(p.Cards, Card{
					Suit: Suit(tmp.Suit),
					Rank: Rank(tmp.Rank),
				})
				cards.Cards = append(cards.Cards, tmp)
			} else {
				p.Cards = append(p.Cards, r.cards[r.cardPos])
				cards.Cards = append(cards.Cards, &pb.Card{
					Rank: pb.Rank(r.cards[r.cardPos].Rank),
					Suit: pb.Suit(r.cards[r.cardPos].Suit),
				})
				r.cardPos++
			}
		}
	}

	for k, cards := range playerCards {
		p := r.getSitPlayer(k)
		not := &pb.DealNot{
			Uid:   p.Uid,
			Final: len(p.Cards) == 5,
			Cards: cards,
		}

		if not.Final {
			p.calcNiuType()
			not.HandResult = &pb.HandResult{
				Type:       pb.NiuType(p.NiuType),
				Multiplier: r.getNiuTypeMultiply(p.NiuType),
				SortedCard: &pb.HandCards{
					Cards: p.packCard(),
				},
			}
		}

		for _, vv := range r.sitBet[p.Sit] {
			r.sendMsgTo(vv, pb.MsgID_DEAL_NOT, not)
		}

		if p.Uid == r.banker {
			r.sendMsgTo(p.Uid, pb.MsgID_DEAL_NOT, not)
		}
	}
}

func (r *NiuNiuRoom) StartTimer(d time.Duration, f func()) {
	r.StopTimer()
	r.AddDelayCall("RoomTimer", d, f)
}

func (r *NiuNiuRoom) StopTimer() {
	r.DelDelayCall("RoomTimer")
}

func (r *NiuNiuRoom) addBet(sit int32, uid int64) {
	v, ok := r.sitBet[sit]
	if ok {
		if utils.Contains(v, uid) {
			return
		}
		v = append(v, uid)
	} else {
		v = []int64{uid}
	}

	r.sitBet[sit] = v
}

// 给没有下注的闲家自动下注
func (r *NiuNiuRoom) autoBet() {
	betList := make([]*pb.BetInfo, 0)
	for _, p := range r.sitPlayer {
		if !p.IsXian || p.getSitBet(p.Sit) != 0 || p.Uid == r.banker {
			continue
		}

		p.setSitBet(p.Sit, r.config.LowBet, p.Uid)
		r.addBet(p.Sit, p.Uid)
		r.totalBet[p.Sit] += r.config.LowBet
		//该座位下玩家自己投注的数量
		betList = append(betList, &pb.BetInfo{
			Sit:      p.Sit,
			Bet:      r.config.LowBet,
			XianBet:  p.getSitBet(p.Sit),
			TotalBet: r.totalBet[p.Sit],
			Uid:      p.Uid,
			Gold:     p.Gold - float32(p.TotalBet),
			SitBet:   p.getSitBet(p.Sit),
		})
	}

	if len(betList) == 0 {
		return
	}

	r.betHighMark, r.notBetHighMark = r.getHighMarkBet()

	bro := &pb.BetBro{
		List:           betList,
		BetHighMark:    r.betHighMark,
		NotBetHighMark: r.notBetHighMark,
	}
	r.sendMsgToAll(pb.MsgID_BET_BRO, bro)
}

func (r *NiuNiuRoom) onHandCard() {
	r.autoBet()
	d := r.updateRoomStage(pb.GameStage_STAGE_DEAL)
	if r.config.BankerMode == pb.GameMode_MODE_ROB_BANKER {
		r.handCard(4)
		r.StartTimer(d, r.onRobBanker)
	} else {
		r.handCard(5)
		r.StartTimer(d, r.onPeekCard)
	}
}

// 抢庄模式下发最后1张牌
func (r *NiuNiuRoom) onHandCard1() {
	d := r.updateRoomStage(pb.GameStage_STAGE_DEAL_2)
	r.handCard(1)
	r.StartTimer(d, r.onPeekCard)
}

func (r *NiuNiuRoom) onRobBanker() {
	d := r.updateRoomStage(pb.GameStage_STAGE_ROB_BANKER)
	r.StartTimer(d, r.onHandCard1)
}

func (r *NiuNiuRoom) onPeekCard() {
	d := r.updateRoomStage(pb.GameStage_STAGE_PEEK)
	r.StartTimer(d, r.onSettle)
}

func (r *NiuNiuRoom) updateDbStatus(status int32) {
	go func() {
		roomInfo := model.NiuNiuRoomInfo{
			Status: status,
		}

		db := common.DBMap["niuniu"].Model(&model.NiuNiuRoomInfo{})
		if err := db.Where("RoomID = ?", r.roomId).Updates(roomInfo).Error; err != nil {
			logger.Errorf("Update NiuNiuRoomInfo Failed, err=%v,data=%v", err, roomInfo)
		}
	}()
}

func (r *NiuNiuRoom) onSettle() {
	settles := make([]*pb.SettleInfo, 0)
	banker := r.getPlayer(r.banker)
	banker.calcNiuType()
	playerWinGold := make(map[int64]float32)
	niuTypeWin := make(map[int64]bool)
	betPlayer := make(map[int64]*model.BetPlayer)
	hasNiuNiu := make(map[int64]bool)

	//分别找出庄家赢的和玩家赢的列表
	flags := make(map[int64]bool)
	for _, p := range r.sitPlayer {
		if p.Uid == r.banker || !p.IsXian {
			continue
		}

		p.calcNiuType()
		bankerWin := r.compareNiuType(banker, p)
		niuTypeWin[p.Uid] = !bankerWin

		for _, uid := range r.sitBet[p.Sit] {
			p1 := r.getPlayer(uid)
			sitBet, ok := p1.SitBet[p.Sit]
			if !ok {
				continue
			}

			bp, ok := betPlayer[p1.Uid]
			if !ok {
				bp = &model.BetPlayer{
					Uid:    p1.Uid,
					SitBet: make([]*model.BetInfo, 0, len(p.SitBet)),
				}
				betPlayer[p1.Uid] = bp
			}

			if p.NiuType == NIU_NIU {
				hasNiuNiu[p1.Uid] = true
			}

			betWin := float32(sitBet.bet)
			maxBetWin := utils.RoundN(float32(sitBet.bet)*float32(p1.Gold)/float32(p1.TotalBet), 1)
			betInfo := &model.BetInfo{
				Sit: p.Sit,
				Bet: sitBet.bet,
			}
			if bankerWin {
				betWin = utils.RoundN(float32(betWin)*r.getNiuTypeMultiply(banker.NiuType), 1)
				if betWin > maxBetWin {
					betWin = maxBetWin
				}
				playerWinGold[r.banker] += betWin
				playerWinGold[p1.Uid] -= betWin
				betInfo.Win = -betWin
			} else {
				betWin = utils.RoundN(float32(betWin)*r.getNiuTypeMultiply(p.NiuType), 1)
				if betWin > maxBetWin {
					betWin = maxBetWin
					flags[p1.Uid] = false
				}
				playerWinGold[r.banker] -= betWin
				playerWinGold[p1.Uid] += betWin
				betInfo.Win = betWin
			}

			bp.SitBet = append(bp.SitBet, betInfo)
		}
	}

	var totalOutWin int64
	var totalOutLose int64
	sitPlayers := make(model.SitPlayers, 0, len(playerWinGold))
	for _, p := range r.player {
		if p.Uid != r.banker && p.TotalBet == 0 {
			continue
		}

		winGold := playerWinGold[p.Uid]
		p.Gold += winGold
		enterInfo := r.findEnterPlayer(p.Uid)
		enterInfo.StashGold = p.StashGold
		enterInfo.Gold = int32(p.Gold)

		settleInfo := &pb.SettleInfo{
			Uid:    p.Uid,
			SitBet: make(map[int32]int32),
			Gold:   p.Gold,
		}

		if sitBet, ok := betPlayer[p.Uid]; ok {
			for _, v := range sitBet.SitBet {
				settleInfo.SitBet[v.Sit] = int32(v.Win)
			}
		}

		settles = append(settles, settleInfo)

		if flag, ok := flags[p.Uid]; ok && flag {
			settleInfo.ActualWin = true
		} else {
			settleInfo.ActualWin = false
		}

		//这里指坐下并且参与本局牌局的玩家
		if p.IsXian {
			settleInfo.HandResult = &pb.HandResult{
				Type:       pb.NiuType(p.NiuType),
				Multiplier: r.getNiuTypeMultiply(p.NiuType),
				SortedCard: &pb.HandCards{
					Cards: p.packCard(),
				},
			}
			sitPlayer := &model.SitPlayer{
				Uid:     p.Uid,
				Sit:     p.Sit,
				NiuType: int8(p.NiuType),
				IsWin:   niuTypeWin[p.Uid],
				Cards:   make([]*model.Card, 0, len(p.Cards)),
			}
			for _, c := range p.Cards {
				sitPlayer.Cards = append(sitPlayer.Cards, &model.Card{
					Rank: int8(c.Rank),
					Suit: int8(c.Suit),
				})
			}
			sitPlayers = append(sitPlayers, sitPlayer)
		} else {
			if winGold > 0 {
				totalOutWin += int64(winGold)
			} else {
				totalOutLose += int64(winGold)
			}
		}
	}

	betPlayers := make(model.BetPlayers, 0, len(betPlayer))
	for _, v := range betPlayer {
		v.TotalWin = playerWinGold[v.Uid]
		betPlayers = append(betPlayers, v)
	}

	roundInfo := &model.NiuNiuRoundInfo{
		RoomID:      r.roomId,
		Round:       r.round,
		BankerRound: r.bankerRound,
		Banker:      r.banker,
		StartTime:   r.roundStartTime,
		EndTime:     time.Now(),
		SitPlayer:   &sitPlayers,
		BetPlayer:   &betPlayers,
		BankerWin:   int32(playerWinGold[r.banker]),
	}

	winLoseList := make([]*model.NiuNiuWinLoseInfo, 0, len(r.player))
	for _, p := range r.player {
		if len(p.SitBet) == 0 && p.Uid != r.banker {
			continue
		}

		info := &model.NiuNiuWinLoseInfo{
			Uid:       p.Uid,
			RoomID:    r.roomId,
			Round:     r.round,
			BuyIn:     p.RoundBuyIn,
			Timestamp: time.Now(),
		}

		if hasNiuNiu[p.Uid] {
			info.HasNiuNiu = 1
		}

		if p.IsXian {
			info.XianBet = p.TotalBet
		} else {
			info.OutBet = p.TotalBet
		}
		info.TotalWin = playerWinGold[p.Uid]
		winLoseList = append(winLoseList, info)
	}

	data, _ := json.Marshal(r.enterPlayer)
	roomInfo := model.NiuNiuRoomInfo{
		EnterPlayer: string(data),
		Round:       r.round,
	}

	go func() {
		db := common.DBMap["niuniu"].Model(&model.NiuNiuRoundInfo{})
		data, _ := json.Marshal(roundInfo)
		logger.Debugf("RoundInfo:%v", string(data))
		if err := db.Create(roundInfo).Error; err != nil {
			logger.Errorf("Create NiuNiuRoundInfo Failed, err=%v,data=%v", err, data)
		}

		db = common.DBMap["niuniu"].Model(&model.NiuNiuWinLoseInfo{})
		data, _ = json.Marshal(winLoseList)
		logger.Debugf("WinLoseInfo:%v", string(data))
		if err := db.Create(&winLoseList).Error; err != nil {
			logger.Errorf("Create NiuNiuWinLoseInfo Failed, err=%v,data=%v", err, data)
		}

		db = common.DBMap["niuniu"].Model(&model.NiuNiuRoomInfo{})
		if err := db.Where("RoomID = ?", r.roomId).Updates(roomInfo).Error; err != nil {
			logger.Errorf("Update NiuNiuRoomInfo Failed, err=%v,data=%v", err, roomInfo)
		}
	}()

	bro := &pb.SettlementBro{
		BankerUid: r.banker,
		OutWin:    totalOutWin,
		OutLose:   totalOutLose,
		Infos:     settles,
	}

	r.sendMsgToAll(pb.MsgID_SETTLEMENT_BRO, bro)
	r.settleInfo = bro.Infos

	d := r.updateRoomStage(pb.GameStage_STAGE_SETTLEMENT)
	r.StartTimer(d, r.onTurnBanker)
}

// 找到座位下正在游戏中的玩家，不包括本局开始后进入坐下的玩家
func (r *NiuNiuRoom) getSitPlayer(sit int32) *Player {
	for _, v := range r.sitPlayer {
		if v.Sit == sit {
			return v
		}
	}

	return nil
}

// 座位是否可以坐下
func (r *NiuNiuRoom) isSitFree(sit int32) bool {
	for _, p := range r.sitPlayer {
		if p.Sit == sit {
			return false
		}
	}

	return true
}

func (r *NiuNiuRoom) getPlayer(rid int64) *Player {
	if player, ok := r.player[rid]; ok {
		return player
	}

	return nil
}

// 玩家刚进入房间，打包所有数据给他
func (r *NiuNiuRoom) packAllFor(p *Player) []*pb.PlayerInfo {
	list := make([]*pb.PlayerInfo, 0)
	for _, v := range r.player {
		info := v.packPlayer(v.Uid == p.Uid || v.IsShow, v.Uid == p.Uid)
		if info.HandResult != nil {
			info.HandResult.Multiplier = r.getNiuTypeMultiply(NiuType(info.HandResult.Type))
		}
		list = append(list, info)
	}

	return list
}

func (r *NiuNiuRoom) updateDelayCalls() {
	for len(r.DelayCalls) > 0 {
		info := r.DelayCalls[len(r.DelayCalls)-1]
		if !time.Now().After(info.deadline) {
			break
		}
		r.DelayCalls = r.DelayCalls[:len(r.DelayCalls)-1]
		info.cb()
	}
}

func (r *NiuNiuRoom) Start() {
	go func() {
		r.stoped = false
		ticker := time.NewTicker(time.Second)
		for !r.stoped {
			defer func() {
				if r := recover(); r != nil {
					var rn = ""
					switch r := r.(type) {
					case string:
						rn = r
					case error:
						rn = r.Error()
					}
					buf := make([]byte, 1024)
					l := runtime.Stack(buf, false)
					errstr := string(buf[:l])
					log.Error("table qeueu event(%s) exec fail error: ----Stack----\n %s", rn, errstr)
				}
			}()

			select {
			case f := <-r.MsgChan:
				f()
			case <-ticker.C:
				r.updateDelayCalls()

				if r.stage == pb.GameStage_STAGE_WAIT_READY {
					r.updateWaitReadyStatus()
				}
			case pkt := <-r.NetPktChan:
				r.onNetMsg(pkt)
			case uid := <-r.OfflineChan:
				r.onOffline(uid)
			}
		}
	}()
}

func (r *NiuNiuRoom) Stop() {
	roomim.ClearRoomMute(r.roomId)
	// 房间销毁时清理 IM 映射，避免 Redis 中残留无效房间数据。
	if err := roomim.CleanupRoom(context.Background(), r.roomId); err != nil {
		logger.Errorf("roomim.CleanupRoom failed, roomId=%v, err=%v", r.roomId, err)
	}
	r.stoped = true
	r.DelayCalls = []*DelayCallInfo{}
	close(r.MsgChan)
	close(r.NetPktChan)
	close(r.OfflineChan)
	common.RoomPublisher.Publish(&common.ClubRoomEvent{
		Type:   "room_delete",
		ClubID: r.clubID,
		RoomID: r.roomId,
	})
}

func (r *NiuNiuRoom) UpdateUserGame(userId int32, roomId string) {
	key := fmt.Sprintf("PublicUserInfo_%v", userId)
	cmd := common.RedisMap["GatewayRedis15"].Client.HMSet(context.Background(), key,
		"nGameId", NIUNIU_GAMEID, "sTableId",
		roomId, "nRoomId", roomId,
	)
	if cmd.Err() != nil {
		logger.Errorf("hmset faild, cmd:%v, err:%v", cmd.String(), cmd.Err())
	}
}

func (r *NiuNiuRoom) DeleteUserGame(userId int32) {
	key := fmt.Sprintf("PublicUserInfo_%v", userId)
	cmd := common.RedisMap["GatewayRedis15"].Client.HDel(context.Background(), key,
		"nGameId", "sTableId", "nRoomId",
	)
	if cmd.Err() != nil {
		logger.Errorf("hdel faild, cmd:%v, err:%v", cmd.String(), cmd.Err())
	}
}

func (r *NiuNiuRoom) UpdateRoomInRedis(data map[string]interface{}) {
	event := &common.ClubRoomEvent{
		ClubID: r.clubID,
		RoomID: r.roomId,
		Data:   data,
		Type:   "room_update",
	}

	common.RoomPublisher.Publish(event)
}

func (r *NiuNiuRoom) CreateRoomInRedis() {
	endTime := r.createTime.Add(time.Duration(r.config.RoomLast) * time.Minute)
	var mapData = map[string]interface{}{
		"roomId":       r.roomId,
		"useSit":       r.getUseSit(),
		"maxSit":       r.getMaxSit(),
		"closeTime":    endTime.Unix(),
		"lowBet":       r.config.LowBet,
		"bankerMode":   int32(r.config.BankerMode),
		"maxTurnRound": r.config.MaxTurnRound,
		"name":         r.name,
		"minPlayer":    r.config.MinPlayer,
		"enterGold":    r.config.EnterGold,
		"password":     r.config.Password,
		"ttl":          int64(time.Until(endTime).Seconds()),
	}

	event := &common.ClubRoomEvent{
		ClubID: r.clubID,
		RoomID: r.roomId,
		Data:   mapData,
		Type:   "room_create",
	}

	common.RoomPublisher.Publish(event)
}
