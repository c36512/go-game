package models

import "time"

type AccountsInfo struct {    // AccountsInfo 模型的定义
	UserID            int        `gorm:"column:UserID;primaryKey;autoIncrement"`
	Accounts          string     `gorm:"column:Accounts"`
	Password          string     `gorm:"column:Password"`
	TGUserName        *string    `gorm:"column:TGUserNmae"`
	NickName          *string    `gorm:"column:NickName"`
	FaceID            *string    `gorm:"column:FaceID"` // 账号类型： 账号 1，微信 2   
	Sex               *int       `gorm:"column:Sex"`
	AccountType       *int8      `gorm:"column:Account_Type"` // 账号类型： 1 正式玩家，2测试  
	PhoneType         *string    `gorm:"column:PhoneType"`
	SysVersion        *string    `gorm:"column:SysVersion"`
	Models            *string    `gorm:"column:Models"`
	RegistChannel     *string    `gorm:"column:RegistChannel"`
	LogonChannel      *string    `gorm:"column:LogonChannel"`
	ShopID            int        `gorm:"column:ShopID;default:1"` // 分店; 表Accounts_InFo中的ChannelID
	LogongIP          *string    `gorm:"column:LogongIP"`
	RegistIP          *string    `gorm:"column:RegistIP"`
	RegisTime         *time.Time `gorm:"column:RegisTime"` // 注册时间
	LogonTime         *time.Time `gorm:"column:LogonTime"`
	BinDingPhone      *string    `gorm:"column:Bin_Ding_PHone"`
	RealName          *string    `gorm:"column:RealName"`
	WeiXinOpenID      *string    `gorm:"column:WeiXin_OpenID"`
	WeiXinUnionID     *string    `gorm:"column:WeiXin_UnionID"`
	HeadUrl           *string    `gorm:"column:HeadUrl"`
	IsAndroid         int        `gorm:"column:IsAndroid;default:0"`
	SafePassWord      *string    `gorm:"column:SafePassWord"`
	ShopAccount       *string    `gorm:"column:ShopAccount"`
	ChannelID         *int       `gorm:"column:ChannelID"`
	UserMark          int        `gorm:"column:UserMark;default:0"`
	LogonPos          *string    `gorm:"column:LogonPos"`
	ClientVersion     *string    `gorm:"column:ClientVersion"`
	ServerVersion     *string    `gorm:"column:ServerVersion"`
	DeviceModel       *string    `gorm:"column:DeviceModel"`
	LogonRealIP       *string    `gorm:"column:Logon_RealIP"`
	InviteCode        *string    `gorm:"column:InviteCode"`
	Mail              *string    `gorm:"column:Mail"`
	Remark            *string    `gorm:"column:Remark"`
	TotalRecharge     float64    `gorm:"column:TotalRecharge;type:decimal(20,2);default:0.00"`
	TotalWithDraw     float64    `gorm:"column:TotalWithDraw;type:decimal(20,2);default:0.00"`
	FirstRecharge     float64    `gorm:"column:FirstRecharge;type:decimal(20,2);default:0.00"`
	FirstRechargeTime *time.Time `gorm:"column:FirstRechargeTime"`
	TgUid             *string    `gorm:"column:TgUid"`
	Address           *string    `gorm:"column:Address"`
}

// TableName 指定表名
func (AccountsInfo) TableName() string {
	return "Accounts_InFo"
}