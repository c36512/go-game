package model

import "time"

type AccountsInfo struct {
	UserID            int64      `gorm:"column:UserID;primaryKey;comment:用户ID" json:"user_id"`
	Accounts          string     `gorm:"column:Accounts;size:126;not null;comment:用户账号" json:"accounts"`
	Password          string     `gorm:"column:Password;size:126;not null;comment:密码" json:"-"`
	TGUserName        *string    `gorm:"column:TGUserNmae;size:126;comment:TG用户username" json:"tg_user_name"`
	NickName          *string    `gorm:"column:NickName;size:100;comment:昵称" json:"nick_name"`
	FaceID            *string    `gorm:"column:FaceID;size:500;comment:头像" json:"face_id"`
	Sex               *int       `gorm:"column:Sex;comment:性别 0男 1女" json:"sex"`
	AccountType       *int8      `gorm:"column:Account_Type;comment:账号类型" json:"account_type"`
	PhoneType         *string    `gorm:"column:PhoneType;size:20;comment:登入机型" json:"phone_type"`
	SysVersion        *string    `gorm:"column:SysVersion;size:32;comment:操作系统版本" json:"sys_version"`
	Models            *string    `gorm:"column:Models;size:255;comment:机器码" json:"models"`
	RegistChannel     *string    `gorm:"column:RegistChannel;size:30;comment:注册渠道" json:"regist_channel"`
	LogonChannel      *string    `gorm:"column:LogonChannel;size:30;comment:登录渠道" json:"logon_channel"`
	ShopID            int        `gorm:"column:ShopID;default:1;comment:分店ID" json:"shop_id"`
	LogonIP           *string    `gorm:"column:LogongIP;size:30;comment:登入IP" json:"logon_ip"`
	RegistIP          *string    `gorm:"column:RegistIP;size:30;comment:注册IP" json:"regist_ip"`
	RegisTime         *time.Time `gorm:"column:RegisTime;comment:注册时间" json:"regis_time"`
	LogonTime         *time.Time `gorm:"column:LogonTime;comment:最近登录时间" json:"logon_time"`
	BindPhone         *string    `gorm:"column:Bin_Ding_PHone;size:20;comment:绑定手机" json:"bind_phone"`
	RealName          string     `gorm:"column:RealName;size:32;default:0;comment:实名认证状态" json:"real_name"`
	WeiXinOpenID      *string    `gorm:"column:WeiXin_OpenID;size:100;comment:微信OpenID" json:"weixin_open_id"`
	WeiXinUnionID     *string    `gorm:"column:WeiXin_UnionID;size:100;comment:微信UnionID" json:"weixin_union_id"`
	HeadUrl           *string    `gorm:"column:HeadUrl;size:500;comment:头像URL" json:"head_url"`
	IsAndroid         int        `gorm:"column:IsAndroid;default:0;comment:是否机器人" json:"is_android"`
	SafePassword      string     `gorm:"column:SafePassWord;size:200;comment:银行密码" json:"-"`
	ShopAccount       *string    `gorm:"column:ShopAccount;size:126;comment:分店账号" json:"shop_account"`
	ChannelID         *int       `gorm:"column:ChannelID;comment:渠道ID" json:"channel_id"`
	UserMark          int        `gorm:"column:UserMark;default:0;comment:用户标记" json:"user_mark"`
	LogonPos          *string    `gorm:"column:LogonPos;size:80;comment:登录经纬度" json:"logon_pos"`
	ClientVersion     *string    `gorm:"column:ClientVersion;size:30;comment:客户端版本" json:"client_version"`
	ServerVersion     *string    `gorm:"column:ServerVersion;size:255;comment:服务端版本" json:"server_version"`
	DeviceModel       *string    `gorm:"column:DeviceModel;size:255;comment:设备型号" json:"device_model"`
	LogonRealIP       *string    `gorm:"column:Logon_RealIP;size:30;comment:真实外网IP" json:"logon_real_ip"`
	InviteCode        string     `gorm:"column:InviteCode;size:100;comment:邀请码" json:"invite_code"`
	Mail              *string    `gorm:"column:Mail;size:100;comment:邮箱" json:"mail"`
	Remark            string     `gorm:"column:Remark;size:100" json:"remark"`
	TotalRecharge     float64    `gorm:"column:TotalRecharge;type:decimal(20,2);default:0.00" json:"total_recharge"`
	TotalWithDraw     float64    `gorm:"column:TotalWithDraw;type:decimal(20,2);default:0.00" json:"total_withdraw"`
	FirstRecharge     float64    `gorm:"column:FirstRecharge;type:decimal(20,2);default:0.00" json:"first_recharge"`
	FirstRechargeTime *time.Time `gorm:"column:FirstRechargeTime" json:"first_recharge_time"`
	TgUid             string     `gorm:"column:TgUid;size:100" json:"tg_uid"`
	Address           string     `gorm:"column:Address;size:100;comment:钱包地址" json:"address"`
	CommissionDepth   int        `gorm:"column:commission_depth;index;comment:分佣层级" json:"commission_depth"`
}

func (AccountsInfo) TableName() string {
	return "Accounts_InFo"
}

type AgentStatsResp struct {
	UserID      int64   `gorm:"column:UserID;primaryKey;comment:用户ID" json:"user_id"`
	FaceID      *string `gorm:"column:FaceID;size:500;comment:头像" json:"face_id"`
	NickName    *string `gorm:"column:NickName;size:100;comment:昵称" json:"nick_name"`
	TGUserName  *string `gorm:"column:TGUserNmae;size:126;comment:TG用户username" json:"tg_user_name"`
	InviteCount int64   `gorm:"column:invite_count;not null;default:0;comment:邀请人数" json:"invite_count"`
	Commission  float64 `gorm:"column:commission;index;comment:代理佣金" json:"commission"`
}
type AgentStatsTotal struct {
	TotalCommission  float64 `gorm:"column:totalCommission;index;comment:总佣金" json:"totalCommission"`
	TotalInviteCount int     `gorm:"column:totalInviteCount;index;comment:总人数" json:"totalInviteCount"`
}
