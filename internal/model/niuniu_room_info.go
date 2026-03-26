package model

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"
)

type Card struct {
	Rank int8
	Suit int8
}

type BasePlayer struct {
	Uid      int32
	HeadID   int32
	NickName string
	//暂存区金币
	StashGold int32
	//桌上筹码数量
	Gold int32
}

type SitPlayer struct {
	Uid     int64
	Sit     int32
	Cards   []*Card
	NiuType int8
	IsWin   bool
}

type BetInfo struct {
	//座位ID
	Sit int32
	//下注额度
	Bet int32
	//输赢
	Win float32
}

type BetPlayer struct {
	Uid      int64
	TotalWin float32 //总输赢
	SitBet   []*BetInfo
}

type BetPlayers []*BetPlayer

func (j BetPlayers) Value() (driver.Value, error) {
	if j == nil {
		return "{}", nil
	}
	b, err := json.Marshal(j)
	if err != nil {
		return nil, err
	}
	/*
	   b, err = utils.GzipCompress(b)

	   	if err != nil {
	   		return nil, err
	   	}

	*/
	return string(b), err
}
func (j *BetPlayers) Scan(value any) error {
	if value == nil {
		*j = make(BetPlayers, 0)
		return nil
	}

	var data []byte

	switch v := value.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	default:
		return errors.New("unsupported type")
	}

	/*
		data, err := utils.GzipDecompress(data)
		if err != nil {
			return err
		}
	*/
	return json.Unmarshal(data, j)
}

type SitPlayers []*SitPlayer

func (j *SitPlayers) Value() (driver.Value, error) {
	if j == nil {
		return "{}", nil
	}
	b, err := json.Marshal(j)
	if err != nil {
		return nil, err
	}
	/*
		b, err = utils.GzipCompress(b)
		if err != nil {
			return nil, err
		}
	*/
	return string(b), nil
}
func (j *SitPlayers) Scan(value any) error {
	if value == nil {
		*j = make(SitPlayers, 0)
		return nil
	}

	var data []byte

	switch v := value.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	default:
		return errors.New("unsupported type")
	}
	/*
		data, err := utils.GzipDecompress(data)
		if err != nil {
			return err
		}
	*/
	return json.Unmarshal(data, j)
}

type NiuNiuRoundInfo struct {
	ID          uint        `gorm:"primaryKey"`
	RoomID      string      `gorm:"size:64;uniqueIndex:uk_room_round;comment:房间ID;column:RoomID"`
	Round       int32       `gorm:"uniqueIndex:uk_room_round;comment:i第几局;column:Round"`
	BankerRound int32       `gorm:"comment:庄家的第几局;column:BankerRound"`
	BankerWin   int32       `gorm:"comment:庄家的输赢;column:BankerWin"`
	Banker      int64       `gorm:"comment:庄家;column:Banker"`
	StartTime   time.Time   `gorm:"comment:本局开始时间;column:StartTime"`
	EndTime     time.Time   `gorm:"comment:本局结算时间;column:EndTime"`
	SitPlayer   *SitPlayers `gorm:"type:json;comment:坐着的玩家以及牌型;column:SitPlayer"`
	BetPlayer   *BetPlayers `gorm:"type:json;comment:玩家的下注信息;column:BetPlayer"`
}

func (NiuNiuRoundInfo) TableName() string {
	return "NiuNiuRoundInfo"
}

type NiuNiuWinLoseInfo struct {
	ID        uint      `gorm:"primaryKey"`
	Uid       int64     `gorm:"index:idx_uid;comment:玩家ID;column:Uid"`
	Timestamp time.Time `gorm:"comment:结算时间;column:Timestamp"`
	RoomID    string    `gorm:"size:64;comment:房间ID;column:RoomID"`
	Round     int32     `gorm:"comment:牌局ID;column:Round"`
	XianBet   int32     `gorm:"comment:闲家的下注额度;column:XianBet"`
	OutBet    int32     `gorm:"comment:旁观的下注额度;column:OutBet"`
	TotalWin  float32   `gorm:"comment:本局总输赢;column:TotalWin"`
	HasNiuNiu int8      `gorm:"comment:是否有牛;column:HasNiuNiu"`
	BuyIn     int32     `gorm:"comment:买入;column:BuyIn"`
}

func (NiuNiuWinLoseInfo) TableName() string {
	return "NiuNiuWinLoseInfo"
}

type NiuNiuRoomInfo struct {
	ID          uint64    `gorm:"primaryKey;"`
	Creator     int64     `gorm:"comment:创建者;column:Creator"`
	ClubId      int32     `gorm:"comment:牌局ID;column:ClubId"` //俱乐部ID
	Name        string    `gorm:"comment:房间名;column:Name"`
	RoomID      string    `gorm:"size:64;uniqueIndex:uk_room;comment:房间ID;column:RoomID"` //房间ID
	Round       int32     `gorm:"comment:牌局ID;column:Round"`                              //当前完成了第几局
	Status      int32     `gorm:"comment:游戏持续时间;column:Status"`                           //1未开始，2进行中，3已经结束
	Config      string    `gorm:"comment:配置数据;column:Config"`                             // JSON 配置
	EnterPlayer string    `gorm:"comment:进入过游戏的玩家;column:EnterPlayer"`
	CreatedAt   time.Time `gorm:"comment:创建时间;column:CreatedAt"`
	EndAt       time.Time `gorm:"comment:结束时间;column:EndAt"`
}

func (NiuNiuRoomInfo) TableName() string {
	return "NiuNiuRoomInfo"
}

type NiuNiuPlayerInfo struct {
	Uid      int64 `gorm:"index:idx_uid;comment:玩家ID;column:Uid"`
	Round    int32 `gorm:"comment:牌局ID;column:Round"`
	XianBet  int32 `gorm:"comment:闲家的下注额度;column:XianBet"`
	OutBet   int32 `gorm:"comment:旁观的下注额度;column:OutBet"`
	TotalWin int32 `gorm:"comment:本局总输赢;column:TotalWin"`
	BuyIn    int32 `gorm:"comment:买入;column:BuyIn"`
}
