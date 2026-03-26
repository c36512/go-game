package niuniu

import (
	"fmt"
	"time"

	"github.com/liangdas/mqantserver/protocol/pb"
	"github.com/liangdas/mqantserver/utils"
	"github.com/spf13/viper"
)

type BetInfo struct {
	uid int64 //用户ID
	bet int32
}

type Player struct {
	Uid          int64              //角色ID  userid
	Sit          int32              //座位编号 1-N，如果没有坐下为0
	OfflineTime  int64              //玩家离线时间(ms)，在线用0
	OfflineRound int32              //离线的局数
	Gold         float32            //带入的金币数量
	IsReady      bool               //是否准备
	NickName     string             //昵称
	Headurl      string             //头像连接
	IsShow       bool               //是否亮牌
	LeaveStatus  int32              //0表示未离开，1表示主动离开下一局会清除离开的玩家
	IsPlay       bool               //本局是否参与游戏
	SitBet       map[int32]*BetInfo //玩家对多个座位的投注数量
	PreSitBet    map[int32]*BetInfo //玩家上局对多个座位的投注数量
	Cards        []Card             //手牌
	NiuType      NiuType            //牛类型
	TotalBet     int32              //玩家当前下注额度
	KeepSitStart time.Time          //离桌留座开始的时间(秒），如果没有离桌留座，那么为-1
	IsXian       bool               //是否为闲家
}

func NewPlayer(uid int64, gold float32) *Player {
	return &Player{
		Uid:       uid,
		Gold:      gold,
		SitBet:    make(map[int32]*BetInfo),
		PreSitBet: make(map[int32]*BetInfo),
		Cards:     make([]Card, 0),
		NiuType:   NIU_INVALID,
		NickName:  fmt.Sprintf("User_%05d", uid),
	}
}

func (p *Player) isKeepSit() bool {
	return !p.KeepSitStart.IsZero()
}

func (p *Player) isSit() bool {
	return p.Sit > 0
}

func (p *Player) getMaxBetSit() int32 {
	var bet int32 = 0
	var sit int32 = 0
	for k, v := range p.SitBet {
		if v.bet > bet {
			bet = v.bet
			sit = k
		}
	}

	return sit
}

// 获取玩家在某个座位下的投注
func (p *Player) getSitBet(sit int32) int32 {
	if v, ok := p.SitBet[sit]; ok {
		return v.bet
	}

	return 0
}

func (p *Player) setSitBet(sit, bet int32, uid int64) *BetInfo {
	betInfo := p.SitBet[sit]
	if betInfo == nil {
		betInfo = &BetInfo{
			bet: 0,
			uid: uid,
		}
		p.SitBet[sit] = betInfo
	}

	betInfo.bet += bet
	p.TotalBet += bet
	return betInfo
}

func (p *Player) getKeepSitTag() string {
	return fmt.Sprintf("keep_sit_%v", p.Uid)
}

func (p *Player) packPlayer(show bool) *pb.PlayerInfo {
	msg := &pb.PlayerInfo{
		Gold:     p.Gold,
		Sit:      p.Sit,
		Nickname: p.NickName,
		Headurl:  p.Headurl,
		IsOnline: p.OfflineTime == 0,
		Uid:      p.Uid,
		SitBet:   make(map[int32]int32),
		Cards:    make([]*pb.Card, 0),
	}

	if p.KeepSitStart.IsZero() {
		msg.KeepSitRemain = -1
	} else {
		msg.KeepSitRemain = max(0, viper.GetInt32("game.keep_sit_time")-int32(time.Now().Sub(p.KeepSitStart).Seconds()))
	}

	for k, v := range p.SitBet {
		msg.SitBet[k] = v.bet
	}

	for _, v := range p.Cards {
		card := &pb.Card{}
		if show {
			card.Rank = pb.Rank(v.Rank)
			card.Suit = pb.Suit(v.Suit)
		}
		msg.Cards = append(msg.Cards, card)
	}

	if len(p.Cards) == 5 && show {
		p.calcNiuType()
		msg.HandResult = &pb.HandResult{
			Type: pb.NiuType(p.NiuType),
			SortedCard: &pb.HandCards{
				Cards: p.packCard(),
			},
		}
	}

	return msg
}

func (p *Player) packCard() []*pb.Card {
	cards := make([]*pb.Card, len(p.Cards))
	for k, v := range p.Cards {
		cards[k] = &pb.Card{
			Rank: pb.Rank(v.Rank),
			Suit: pb.Suit(v.Suit),
		}
	}

	return cards
}

func (p *Player) calcNiuType() {
	if p.NiuType != NIU_INVALID {
		return
	}

	cards, niuType := CalcNiuType(p.Cards)
	p.NiuType = niuType
	if len(cards) == 5 {
		return
	}

	for _, v := range cards {
		for k, v1 := range p.Cards {
			if v.Rank == v1.Rank && v.Suit == v1.Suit {
				p.Cards = utils.RemoveAt(p.Cards, k)
				break
			}
		}
	}

	p.Cards = append(cards, p.Cards...)
}

// 玩家离线了
func (p *Player) offline(round int32) {
	p.OfflineTime = time.Now().UnixMicro()
	p.OfflineRound = round
}

func (p *Player) online() {
	p.OfflineTime = 0
	p.OfflineRound = 0
	p.LeaveStatus = 0
}

func (p *Player) isOnline() bool {
	return p.OfflineTime == 0
}
