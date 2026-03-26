package record_db

import "time"

type PaiJuWinLoseRecord struct {
	ID               int64     `gorm:"primaryKey;autoIncrement;column:id"`
	UserID           int64     `gorm:"column:UserID"`
	GameType         int       `gorm:"column:GameType;comment:游戏类型"`
	Session          int       `gorm:"column:Session;comment:场次"`
	WinLose          float64   `gorm:"column:WinLose;type:double(20,2);comment:输赢情况"`
	DrawWater        float64   `gorm:"column:DrawWater;type:double(20,2);comment:抽水"`
	XiaZhu           float64   `gorm:"column:XiaZhu;type:double(20,2);default:0.00;comment:下注金额"`
	Valid            float64   `gorm:"column:Valid;type:double(20,2);default:0.00;comment:有效投注额"`
	PaiJuID          string    `gorm:"column:PaiJuId;type:char(30);comment:牌局ID"`
	CreateTime       time.Time `gorm:"column:CreatetTime"`
	NType            int       `gorm:"column:nType;default:0;comment:记录类型"`
	ElseInfo         string    `gorm:"column:ElseInfo;type:varchar(4096);comment:扩展信息JSON"`
	TableID          string    `gorm:"column:TableId;type:varchar(100);comment:桌子ID"`
	InPoolCount      int       `gorm:"column:InPoolCount;default:0;comment:入池局数"`
	RaiseCountBFlop  int       `gorm:"column:RaiseCountBFlop;default:0;comment:翻牌前加注局数"`
	AllInAndWinCount int       `gorm:"column:AllInAndWinCount;default:0;comment:AllIn且获胜局数"`
	WinCount         int       `gorm:"column:WinCount;default:0;comment:赢的局数"`
	QiPaiCount       int       `gorm:"column:QiPaiCount;default:0;comment:弃牌局数"`
	GoldType         int       `gorm:"column:GoldType;default:0"`
	ClubID           int       `gorm:"column:ClubId;default:0"`
	TableNameX       string    `gorm:"column:TableName;type:varchar(300)"`
	AllInCount       int       `gorm:"column:AllInCount;default:0"`
	HandProfit       float64   `gorm:"column:HandProfit;type:decimal(20,2);comment:手均盈利"`
	OpCount          int       `gorm:"column:OpCount;default:0;comment:是否有操作"`
	SeeFlop          int       `gorm:"column:SeeFlop;default:0;comment:看到翻牌圈"`
	ReachShowdown    int       `gorm:"column:ReachShowdown;default:0;comment:摊牌次数"`
	InsureBuy        float64   `gorm:"column:InsureBuy;type:decimal(20,2);comment:保险投入"`
	InsureWin        float64   `gorm:"column:InsureWin;type:decimal(20,2);comment:保险收入"`
	ChouShuiType     int8      `gorm:"column:ChouShuiType;default:0;comment:抽水类型"`
	TableStatus      int       `gorm:"column:TableStatus;default:0"`
}

func (PaiJuWinLoseRecord) TableName() string {
	return "PaiJuWinLoseRecord"
}
