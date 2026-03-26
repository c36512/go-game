package niuniu

import (
	"encoding/json"
	"math/rand"
	"runtime"
	"strconv"
	"time"

	"github.com/liangdas/mqant/log"
	"github.com/liangdas/mqantserver/internal/handler"
	"github.com/liangdas/mqantserver/internal/logger"
	"github.com/liangdas/mqantserver/internal/model"
	"github.com/liangdas/mqantserver/niuniu_server/network"
	"github.com/liangdas/mqantserver/protocol/pb"
	"github.com/liangdas/mqantserver/utils"
	"github.com/spf13/viper"
)

const MAX_SIT = 4

var stageDuration = map[pb.GameStage]int32{
	//准备阶段没有计时器，等待条件满足才会继续进行
	pb.GameStage_STAGE_WAIT_READY: 0,
	pb.GameStage_STAGE_NEXT_ROUND: 4,
	pb.GameStage_STAGE_BET:        10,
	pb.GameStage_STAGE_DEAL:       5,
	pb.GameStage_STAGE_ROB_BANKER: 10,
	pb.GameStage_STAGE_DEAL_2:     10,
	pb.GameStage_STAGE_PEEK:       30,
	pb.GameStage_STAGE_SETTLEMENT: 5,
}

type NiuNiuRoom struct {
	BaseRoom
	player         map[string]*Player
	sitPlayer      map[string]*Player
	roomId         string
	config         *pb.GameConfig
	stage          pb.GameStage
	totalBet       map[int32]int32 //每个座位的总投注
	banker         int64           //庄家
	cards          []Card
	cardPos        int
	round          int32
	ticker         *utils.CancelTicker
	bankerRound    int32 //当前玩家坐庄了多少局
	betHighMark    int32 //下注过的玩家限红
	notBetHighMark int32 //没下注过的玩家限红
	enterPlayer    map[int64]struct{}
	StageBegin     int64 //当前阶段开始的时间(ms)
	NetMsgHandler  map[uint32]*handlerInfo
	roundStartTime time.Time
	bankerSit      int32 // 庄家的座位号
	RG             *rand.Rand
	dispatchCard   *pb.CardDispatchReq
}

func NewNiuNiuRoom(roomId string) *NiuNiuRoom {
	room := &NiuNiuRoom{
		BaseRoom: BaseRoom{
			stoped:      false,
			functions:   make(map[string]interface{}),
			session:     make(map[string]*network.ClientSession),
			MsgChan:     make(chan func(), 16),
			NetPktChan:  make(chan *handler.SessionPacket, 256),
			OfflineChan: make(chan int64, 16),
			DelayCalls:  make([]*DelayCallInfo, 0),
		},
		player:        map[string]*Player{},
		sitPlayer:     map[string]*Player{},
		roomId:        roomId,
		round:         0,
		ticker:        utils.NewCancelTicker(),
		stage:         pb.GameStage_STAGE_WAIT_READY,
		enterPlayer:   make(map[int64]struct{}),
		NetMsgHandler: make(map[uint32]*handlerInfo),
		StageBegin:    time.Now().UnixMilli(),
		totalBet:      make(map[int32]int32),
		RG:            rand.New(rand.NewSource(time.Now().UnixNano())),
	}
	room.cards = make([]Card, 0, 52)
	room.RegistNetMsg()

	return room
}

func (r *NiuNiuRoom) getMaxSit() int32 {
	if r.config.MaxSit > 0 {
		return r.config.MaxSit
	}

	return MAX_SIT
}

func (r *NiuNiuRoom) isAllShow() bool {
	for _, v := range r.sitPlayer {
		if v.isXian() && !v.IsShow {
			return false
		}
	}

	return true
}

func (r *NiuNiuRoom) delPlayer(uid int64) {
	suid := strconv.Itoa(int(uid))
	delete(r.player, suid)
	delete(r.sitPlayer, suid)
	delete(r.session, suid)
}

func (r *NiuNiuRoom) onOffline(uid int64) {
	p := r.getPlayer(uid)
	if p == nil {
		return
	}

	delete(r.session, strconv.Itoa(int(uid)))
	p.offline(r.round)

	//通知其它玩家掉线
	bro := &pb.LeaveBro{
		Uid:    []int64{uid},
		Status: 1,
	}
	r.sendMsgToAll("NiuNiu/OnLeaveBro", pb.MsgID_LEAVE_BRO, bro)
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
		return r.config.Multiple[1]
	} else if niuType >= NIU_7 && niuType <= NIU_8 {
		return r.config.Multiple[2]
	} else if niuType == NIU_9 {
		return r.config.Multiple[3]
	} else if niuType == BOMB {
		return r.config.Multiple[4]
	} else if niuType == NIU_NIU || niuType == FIVE_FLOWER || niuType == FIVE_SMALL {
		return r.config.Multiple[5]
	}

	return r.config.Multiple[0]
}

func (r *NiuNiuRoom) getStageDuration(stage pb.GameStage) int32 {
	return stageDuration[stage]
}

func (r *NiuNiuRoom) shuffleCards() {
	r.cardPos = 0
	for suit := DIAMOND; suit <= SPADE; suit++ {
		for rank := A; rank <= K; rank++ {
			r.cards = append(r.cards, Card{
				Suit: suit,
				Rank: rank,
			})
		}
	}

	for i := len(r.cards) - 1; i > 0; i-- {
		j := r.RG.Intn(i + 1)
		r.cards[i], r.cards[j] = r.cards[j], r.cards[i]
	}
}

func (r *NiuNiuRoom) getSitNum() (num int32) {
	return int32(len(r.sitPlayer))
}

// 返回下注次总额以及没有下注的闲家数
func (r *NiuNiuRoom) getBetNum() (int32, int32) {
	var totalBet int32
	var notBetNum int32
	for _, v := range r.totalBet {
		totalBet += v
	}

	for _, p := range r.sitPlayer {
		if len(p.SitBet) == 0 && p.isXian() {
			notBetNum++
			continue
		}
	}

	return totalBet, notBetNum
}

// 获取还没有下注的闲家可以下注的最大额度（为还没有下注的闲家预留 底注×未下注玩家数×最大倍数）
// 返回下注过的玩家，可以下注的最大额度以及没有下注过的闲家可以下注的最大额度
func (r *NiuNiuRoom) getHighMarkBet() (int32, int32) {
	betCount, notBetNum := r.getBetNum()
	maxMultiply := r.config.Multiple[5]
	keepBet := maxMultiply * float32(betCount)
	banker := r.getPlayer(r.banker)
	remain := int32((float32(banker.Gold) - keepBet) / maxMultiply)
	if notBetNum == 0 {
		return remain, remain
	} else {
		return remain - notBetNum*r.config.LowBet, remain
	}
}

func (r *NiuNiuRoom) chooseFirstBanker() {
	if r.banker != 0 {
		return
	}
	var total int32
	for _, p := range r.sitPlayer {
		if p.isSit() && p.Gold >= r.config.BankerGold {
			total += p.Gold
		}
	}

	if total == 0 {
		return
	}

	val := r.RG.Intn(int(total))
	for _, p := range r.sitPlayer {
		if p.isSit() && p.Gold >= r.config.BankerGold {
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

func (r *NiuNiuRoom) chooseBanker() {
	if r.config.BankerMode != pb.GameMode_MODE_TURN_BANKER {
		return
	}

	if r.banker == 0 {
		r.chooseFirstBanker()
		return
	}

	needChange := false
	for {
		banker := r.getPlayer(r.banker)
		if banker == nil {
			needChange = true
			break
		}

		if banker.Gold < r.config.BankerGold {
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
		return
	}

	r.banker = 0
	for sit := 0; sit < int(r.getMaxSit()); sit++ {
		p := r.getSitPlayer((r.bankerSit+int32(sit))%r.getMaxSit() + 1)
		if p == nil || !p.isSit() || p.Gold < r.config.BankerGold {
			continue
		}

		r.changeBanker(p.Uid, p.Sit)
		break
	}
}

func (r *NiuNiuRoom) playerSit(p *Player, sit int32) {
	p.Sit = sit
	if sit == 0 {
		delete(r.sitPlayer, strconv.Itoa(int(p.Uid)))
	} else {
		r.sitPlayer[strconv.Itoa(int(p.Uid))] = p
	}
}

// 没有庄家会进入这个阶段
func (r *NiuNiuRoom) onWait(allStandup bool) {
	if r.stage == pb.GameStage_STAGE_WAIT_READY {
		return
	}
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
			r.sendMsgToAll("NiuNiu/SitBro", pb.MsgID_SIT_BRO, sitBro)
		}
	}

	r.updateRoomStage(pb.GameStage_STAGE_WAIT_READY)
}

// 下一局开始，清理本局数据
func (r *NiuNiuRoom) onNextRound() {
	standups := make([]int64, 0)
	leaves := make([]int64, 0)
	now := time.Now()
	for _, v := range r.player {
		v.Cards = []Card{}
		v.IsShow = false
		v.PreSitBet = v.SitBet
		v.SitBet = map[int32]*BetInfo{}
		v.NiuType = NIU_INVALID
		v.TotalBet = 0
		if v.Gold < r.config.LowMarkSit {
			r.playerSit(v, 0)
			standups = append(standups, v.Uid)
		}
		if v.LeaveStatus == 1 || (v.OfflineRound > 0 && r.round-v.OfflineRound > 1) {
			leaves = append(leaves, v.Uid)
		} else if v.LeaveStatus == 2 && (now.Unix()-v.OfflineTime/1000) > viper.GetInt64("game.keep_sit_time") {
			leaves = append(leaves, v.Uid)
		}
	}

	clear(r.totalBet)

	if len(standups) > 0 {
		sitBro := &pb.SitBro{
			Uid:    standups,
			Sit:    0,
			Reason: 1,
		}
		r.sendMsgToAll("NiuNiu/SitBro", pb.MsgID_SIT_BRO, sitBro)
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
		r.sendMsgToAll("", pb.MsgID_LEAVE_BRO, leaveBro)
	}

	r.chooseBanker()

	if r.banker == 0 {
		logger.Infof("Banker Invalid:RoomID=%v", r.roomId)
		r.onWait(true)
		return
	}

	if r.getSitNum() < r.config.MinPlayer {
		logger.Infof("PlayerNum Invalid:RoomID=%v", r.roomId)
		r.onWait(false)
		return
	}

	r.shuffleCards()
	r.round++
	r.bankerRound++
	r.roundStartTime = time.Now()
	r.betHighMark, r.notBetHighMark = r.getHighMarkBet()

	msg := &pb.NextRoundBro{
		Round:          r.round,
		Banker:         r.banker,
		BetHighMark:    r.betHighMark,
		NotBetHighMark: r.notBetHighMark,
	}

	r.sendMsgToAll("NiuNiu/NextRoundBro", pb.MsgID_NEXTROUND_BRO, msg)
	d := r.updateRoomStage(pb.GameStage_STAGE_NEXT_ROUND)
	r.StartTimer(d, r.onBet)
}

// 进入下注阶段
func (r *NiuNiuRoom) onBet() {
	for _, p := range r.player {
		p.IsPlay = true
	}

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
	r.StageBegin = time.Now().UnixMilli()
	r.sendMsgToAll("NiuNiu/RoundStatusBro", pb.MsgID_ROUND_STATUS_BRO, bro)
	return time.Second * time.Duration(d)
}

// 发牌并且广播给玩家
func (r *NiuNiuRoom) handCard(num int) {
	for k, p := range r.sitPlayer {
		if !p.isSit() {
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

		cards := &pb.HandCards{}
		for i := 0; i < num; i++ {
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

		r.sendMsgExcept(k, "NiuNiu/DealNot", pb.MsgID_DEAL_NOT, not)
	}
}

func (r *NiuNiuRoom) StartTimer(d time.Duration, f func()) {
	r.ticker.Start(d, func() {
		r.PutFunc(f)
	})
}

func (r *NiuNiuRoom) StopTimer() {
	r.ticker.Stop()
}

// 给没有下注的闲家自动下注
func (r *NiuNiuRoom) autoBet() {
	betList := make([]*pb.BetInfo, 0)
	for _, p := range r.sitPlayer {
		if !p.isXian() || p.getSitBet(p.Sit) != 0 || p.Uid == r.banker {
			continue
		}

		p.setSitBet(p.Sit, r.config.LowBet, p.Uid)
		r.totalBet[p.Sit] += r.config.LowBet
		//该座位下玩家自己投注的数量
		betList = append(betList, &pb.BetInfo{
			Sit:      p.Sit,
			Bet:      r.config.LowBet,
			XianBet:  p.getSitBet(p.Sit),
			TotalBet: r.totalBet[p.Sit],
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

// 获取所有位置下注的玩家
func (r *NiuNiuRoom) getBetSitPlayer() map[int32][]*Player {
	betPlayers := make(map[int32][]*Player, 0)
	for _, p := range r.sitPlayer {
		if p.Uid == r.banker || !p.isXian() {
			continue
		}

		for _, p1 := range r.player {
			if _, ok := p1.SitBet[p.Sit]; !ok {
				continue
			}
			if _, ok := betPlayers[p.Sit]; ok {
				betPlayers[p.Sit] = append(betPlayers[p.Sit], p1)
			} else {
				betPlayers[p.Sit] = []*Player{
					p1,
				}
			}
		}
	}

	return betPlayers
}

func (r *NiuNiuRoom) onSettle() {
	settles := make([]*pb.SettleInfo, 0)
	banker := r.getPlayer(r.banker)
	banker.calcNiuType()
	playerWinGold := make(map[int64]int32)
	niuTypeWin := make(map[int64]bool)
	betPlayer := make(map[int64]*model.BetPlayer)

	//分别找出庄家赢的和玩家赢的列表
	flags := make(map[int64]bool)
	for _, p := range r.sitPlayer {
		if p.Uid == r.banker || !p.isXian() {
			continue
		}

		p.calcNiuType()
		bankerWin := r.compareNiuType(banker, p)
		niuTypeWin[p.Uid] = !bankerWin

		for _, p1 := range r.player {
			sitBet, ok := p1.SitBet[p.Sit]
			if !ok {
				continue
			}

			bp, ok := betPlayer[p1.Uid]
			if !ok {
				bp = &model.BetPlayer{
					Uid:    p.Uid,
					SitBet: make([]*model.BetInfo, 0, len(p.SitBet)),
				}
				betPlayer[p1.Uid] = bp
			}

			betWin := sitBet.bet
			maxBetWin := betWin + betWin*int32(float32(p1.Gold-p1.TotalBet)/float32(p1.TotalBet))
			betInfo := &model.BetInfo{
				Sit: p.Sit,
				Bet: sitBet.bet,
			}
			if bankerWin {
				betWin = int32(float32(betWin) * r.getNiuTypeMultiply(banker.NiuType))
				if betWin > maxBetWin {
					betWin = maxBetWin
				}
				playerWinGold[r.banker] += betWin
				playerWinGold[p1.Uid] -= betWin
				betInfo.Win = -betWin
			} else {
				betWin = int32(float32(betWin) * r.getNiuTypeMultiply(p.NiuType))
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

	sitPlayers := make(model.SitPlayers, 0, len(playerWinGold))
	for _, p := range r.player {
		if p.Uid != r.banker && p.TotalBet == 0 {
			continue
		}

		p.Gold += playerWinGold[p.Uid]

		settleInfo := &pb.SettleInfo{
			Uid:     p.Uid,
			WinGold: playerWinGold[p.Uid],
			Gold:    p.Gold,
		}
		settles = append(settles, settleInfo)

		if flag, ok := flags[p.Uid]; ok && flag {
			settleInfo.ActualWin = true
		} else {
			settleInfo.ActualWin = false
		}

		if p.isXian() {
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
			TotalBet:  p.TotalBet,
			Timestamp: time.Now(),
		}
		info.TotalWin = playerWinGold[p.Uid]
		winLoseList = append(winLoseList, info)
	}

	enterPlayer := make([]int64, 0)
	for k, _ := range r.enterPlayer {
		enterPlayer = append(enterPlayer, k)
	}

	data, _ := json.Marshal(&enterPlayer)
	roomInfo := model.NiuNiuRoomInfo{
		EnterPlayer: string(data),
		Round:       r.round,
	}

	if NiuNiuDB != nil {
		go func() {
			db := NiuNiuDB.Model(&model.NiuNiuRoundInfo{}).Debug()
			data, _ := json.Marshal(roundInfo)
			logger.Debugf("RoundInfo:%v", string(data))
			if err := db.Create(roundInfo).Error; err != nil {
				logger.Errorf("Create NiuNiuRoundInfo Failed, err=%v,data=%v", err, data)
			}

			db = NiuNiuDB.Model(&model.NiuNiuWinLoseInfo{})
			data, _ = json.Marshal(winLoseList)
			logger.Debugf("WinLoseInfo:%v", string(data))
			if err := db.Create(&winLoseList).Error; err != nil {
				logger.Errorf("Create NiuNiuWinLoseInfo Failed, err=%v,data=%v", err, data)
			}

			db = NiuNiuDB.Model(&model.NiuNiuRoomInfo{}).Debug()
			if err := db.Where("RoomID = ?", r.roomId).Updates(roomInfo).Error; err != nil {
				logger.Errorf("Update NiuNiuRoomInfo Failed, err=%v,data=%v", err, roomInfo)
			}
		}()
	}

	bro := &pb.SettlementBro{
		BankerUid: r.banker,
		Infos:     settles,
	}

	r.sendMsgToAll("NiuNiu/OnSettleBro", pb.MsgID_SETTLEMENT_BRO, bro)

	d := r.updateRoomStage(pb.GameStage_STAGE_SETTLEMENT)
	r.StartTimer(d, r.onNextRound)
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
	key := strconv.Itoa(int(rid))
	if player, ok := r.player[key]; ok {
		return player
	}

	return nil
}

func (r *NiuNiuRoom) getAllPlayers() []string {
	players := make([]string, 0, len(r.player))
	for k := range r.player {
		players = append(players, k)
	}

	return players
}

func (r *NiuNiuRoom) getPlayersExcept(except []string) []string {
	players := make([]string, 0, len(r.player)-len(except))
	for k := range r.player {
		if utils.Contains(except, k) {
			continue
		}

		players = append(players, k)
	}

	return players
}

// 玩家刚进入房间，打包所有数据给他
func (r *NiuNiuRoom) packAllFor(p *Player) []*pb.PlayerInfo {
	list := make([]*pb.PlayerInfo, 0)
	for _, v := range r.player {
		list = append(list, v.packPlayer(v.Uid == p.Uid || v.IsShow))
	}

	return list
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
				break
			case <-ticker.C:
				if len(r.DelayCalls) == 0 {
					break
				}
				info := r.DelayCalls[len(r.DelayCalls)-1]
				if time.Now().After(info.deadline) {
					r.DelayCalls = r.DelayCalls[:len(r.DelayCalls)-1]
					info.cb()
				}
				break
			case pkt := <-r.NetPktChan:
				r.onNetMsg(pkt)
				break
			case uid := <-r.OfflineChan:
				r.onOffline(uid)
				break
			}
		}
	}()
}

func (r *NiuNiuRoom) Stop() {
	r.stoped = true
	close(r.MsgChan)
}
