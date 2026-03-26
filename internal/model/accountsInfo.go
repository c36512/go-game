package model

// AccountsInfo
type AccountsInfo struct {
	UserID            int32  `gorm:"column:UserID;primary_key;NOT NULL;comment:'用户ID'"`
	Accounts          string `gorm:"column:Accounts;NOT NULL;comment:'用户账号'"`
	Password          string `gorm:"column:Password;NOT NULL"`
	NickName          string `gorm:"column:NickName;default:NULL;comment:'昵称'"`
	FaceID            string `gorm:"column:FaceID;default:NULL;comment:'头像'"`
	Sex               int32  `gorm:"column:Sex;default:NULL;comment:'性别  0：男，1: 女'"`
	ACcountTYpe       int8   `gorm:"column:Account_Type;default:NULL;comment:'账号类型   1、普通账号(输入账号密码登陆的)\r\n2 测试账号、0 游客、4观察账号'"`
	PhoneType         string `gorm:"column:PhoneType;default:NULL;comment:'登入机型'"`
	SysVersion        string `gorm:"column:SysVersion;default:NULL;comment:'操作系统版本号	记录玩家系统版本'"`
	Models            string `gorm:"column:Models;default:NULL;comment:'机器码	登入机器的机器码(俱乐部2.3版本用作推广码)'"`
	RegistChannel     string `gorm:"column:RegistChannel;default:NULL;comment:'账号注册渠道   \r\n1.官网；2AppStore；3应用宝；4….预留扩展其他渠道，如小米应用商城，华为应用商城\r\n'"`
	LogonChannel      string `gorm:"column:LogonChannel;default:NULL;comment:'登录渠道   \r\n1.官网；2AppStore；3应用宝；4….预留扩展其他渠道，如小米应用商城，华为应用商城\r\n'"`
	ShopID            int32  `gorm:"column:ShopID;default:1;comment:'分店id(渠道id)：  该id 是获取 群组中的游戏配置'"`
	LogongIP          string `gorm:"column:LogongIP;default:NULL;comment:'登入IP ：\r\n最近登陆的时间，另外这个变化可以在用户登陆日志（后台可查）中查出最近3个月的登陆记录或者最近100条登陆记录（ID，昵称，登入渠道，登入机型，机器码，IP，时间）\r\n'"`
	RegistIP          string `gorm:"column:RegistIP;default:NULL;comment:'注册IP'"`
	RegisTime         string `gorm:"column:RegisTime;default:NULL;comment:'注册时间'"`
	LogonTime         string `gorm:"column:LogonTime;default:NULL;comment:'登入时间	最近登陆的时间，另外这个变化可以在用户登陆日志（后台可查）中查出最近3个月的登陆记录或者最近100条登陆记录（ID，昵称，登入渠道，登入机型，机器码，IP，时间）\r\n'"`
	BInDIngPHOne      string `gorm:"column:Bin_Ding_PHone;default:NULL;comment:'绑定手机：预留'"`
	RealName          string `gorm:"column:RealName;default:0;comment:'实名认证： 0 :未认证，>0 ,认证ID（后台根据ID查询身份证和姓名）'"`
	WEiXinOPenID      string `gorm:"column:WeiXin_OpenID;default:NULL;comment:'在应用下的唯一ID'"`
	WEiXinUNionID     string `gorm:"column:WeiXin_UnionID;default:NULL;comment:'用户在我们公司账号下的全局唯一ID'"`
	HeadUrl           string `gorm:"column:HeadUrl;default:NULL;comment:'头像Url'"`
	IsAndroid         int32  `gorm:"column:IsAndroid;default:0;comment:'是否机器人  0:不是  1是'"`
	SafePassWord      string `gorm:"column:SafePassWord;NOT NULL;comment:'银行密码'"`
	ShopAccount       string `gorm:"column:ShopAccount;default:NULL;comment:'分店账号'"`
	ChannelID         int32  `gorm:"column:ChannelID;default:NULL;comment:'渠道id'"`
	UserMark          int32  `gorm:"column:UserMark;default:0;comment:'0 普通用户   1001 主播'"`
	LogonPos          string `gorm:"column:LogonPos;default:NULL;comment:'登录的经纬度 json格式 [经度,纬度]'"`
	ClientVersion     string `gorm:"column:ClientVersion;default:NULL;comment:'客户端版本号'"`
	ServerVersion     string `gorm:"column:ServerVersion;default:NULL;comment:'服务端版本号'"`
	DeviceModel       string `gorm:"column:DeviceModel;default:NULL;comment:'设备型号'"`
	LOgonREalIP       string `gorm:"column:Logon_RealIP;default:NULL;comment:'上次登录的真实外网ip'"`
	InviteCode        string `gorm:"column:InviteCode;default:;comment:'邀请码'"`
	Mail              string `gorm:"column:Mail;default:NULL;comment:'邮箱'"`
	Remark            string `gorm:"column:Remark;default:"`
	TotalRecharge     string `gorm:"column:TotalRecharge;default:0.00"`
	TotalWithDraw     string `gorm:"column:TotalWithDraw;default:0.00"`
	FirstRecharge     string `gorm:"column:FirstRecharge;default:0.00"`
	FirstRechargeTime string `gorm:"column:FirstRechargeTime;default:NULL"`
	TgUid             string `gorm:"column:TgUid;default:"`
	Address           string `gorm:"column:Address;default:;comment:'钱包地址'"`
}

// TableName 表名
func (a *AccountsInfo) TableName() string {
	return "Accounts_InFo"
}

// --- 存储过程调用参数结构体 (对应 LogonLink.lua) ---

// LogonAccountsNewParams 登录存储过程参数
// 参数根据 Lua 逻辑：账号, 密码, 账号类型, 渠道, 机器码, IP, 位置, 令牌用户ID, 登录位置, 版本, 服务器版本, 设备型号, 系统版本, 真实IP
type LogonAccountsNewParams struct {
	Accounts      string // 账号
	Password      string // 密码
	AccountType   string // 账号类型
	Channel       string // 渠道
	Models        string // 机器码
	IP            string // IP
	Location      string // 位置
	TokenUserId   int32  // 令牌用户ID
	LogonPos      string // 登录位置
	Versions      string // 版本
	ServerVersion string // 服务器版本
	DeviceModel   string // 设备型号
	SysVersion    string // 系统版本
	RealIp        string // 真实IP
}

// RegistAccountsParams 注册存储过程参数
// 对应 Lua 中的 OnRegist_Module 逻辑
// 参数顺序根据 Lua 实现：账号, 密码, 账号类型, 昵称, 头像ID, 性别, 渠道, IP, 平台, 版本, 推荐码, 店铺ID, Telegram用户ID, 预留参数, Telegram用户名(Base64编码)
type RegistAccountsParams struct {
	Accounts         string // 账号
	Password         string // 密码
	AccountType      string // 账号类型
	NickName         string // 昵称
	FaceID           string // 头像ID
	Sex              string // 性别
	Channel          string // 渠道
	IP               string // IP
	Platform         string // 平台
	Versions         string // 版本
	InviteCode       string // 邀请码
	ShopID           string // 店铺ID
	TgUid            string // Telegram用户ID
	Reserved         string // 预留参数
	TgUserNameBase64 string // Telegram用户名(Base64编码)
}

// RegistResult 对应注册存储过程的返回行
type RegistResult struct {
	UserID      int64  `gorm:"column:UserID"`       // 用户ID 注册返回
	Code        int64  `gorm:"column:ErrCode"`      // 业务返回码 (数据库返回字符串类型)
	Nickname    string `gorm:"column:sNickName"`    // 昵称
	Gender      string `gorm:"column:nSex"`         // 性别 (数据库返回字符串类型)
	FaceID      string `gorm:"column:sFaceID"`      // 头像ID (数据库返回字符串类型)
	Gold        string `gorm:"column:Gold"`         // 金币 (数据库返回字符串类型)
	Channel     string `gorm:"column:Channel"`      // 渠道
	ShopID      string `gorm:"column:nShopID"`      // 店铺ID (映射 GroupChannelID AS nShopID，数据库返回字符串类型)
	AccountType string `gorm:"column:Account_Type"` // 账号类型 (数据库返回字符串类型)
	RegistIP    string `gorm:"column:RegistIP"`     // 注册IP
	RegisTime   string `gorm:"column:nRegisTime"`   // 注册时间
}

// LogonResult 对应登录存储过程 Logon_Accounts_new 的返回行
type LogonResult struct {
	StrUserID    int64  `gorm:"column:strUserID"`     // 用户ID Logon_Accounts_new 返回
	Code         int64  `gorm:"column:nErrCode"`      // 业务返回码 (数据库返回字符串类型)
	Nickname     string `gorm:"column:sNickName"`     // 昵称
	FaceID       string `gorm:"column:sFaceID"`       // 头像ID (数据库返回字符串类型)
	Gender       string `gorm:"column:nSex"`          // 性别 (数据库返回字符串类型)
	Gold         string `gorm:"column:Gold"`          // 金币 (数据库返回字符串类型)
	Mobile       string `gorm:"column:sMobilePhone"`  // 手机号
	ServerID     string `gorm:"column:nServerId"`     // 服务器ID (数据库返回字符串类型)
	IP           string `gorm:"column:sIp"`           // IP地址
	Port         string `gorm:"column:nPort"`         // 端口 (数据库返回字符串类型)
	TimeDiff     string `gorm:"column:nTimeDiff"`     // 时间差 (数据库返回字符串类型)
	Channel      string `gorm:"column:sChannel"`      // 渠道
	ShopID       string `gorm:"column:nShopID"`       // 店铺ID (映射 nChannelID AS nShopID，数据库返回字符串类型)
	SafeGold     string `gorm:"column:nSafeGold"`     // 安全金币 (数据库返回字符串类型)
	AccountType  string `gorm:"column:AccountType"`   // 账号类型
	ShopAccount  string `gorm:"column:sShopAccount"`  // 店铺账号
	Exp          string `gorm:"column:nExp"`          // 经验值 (数据库返回字符串类型)
	Diamonds     string `gorm:"column:nDiamonds"`     // 钻石 (数据库返回字符串类型)
	Skin1        string `gorm:"column:nSkin1"`        // 皮肤1 (数据库返回字符串类型)
	Skin2        string `gorm:"column:nSkin2"`        // 皮肤2 (数据库返回字符串类型)
	Skin3        string `gorm:"column:nSkin3"`        // 皮肤3 (数据库返回字符串类型)
	Email        string `gorm:"column:sEmail"`        // 邮箱
	SafePassword string `gorm:"column:sSafePassWard"` // 安全密码
	RegisTime    string `gorm:"column:nRegisTime"`    // 注册时间
	Address      string `gorm:"column:sAddress"`      // 地址
}

type BindAddrResult struct {
	BinDingPhone string `gorm:"column:Bin_Ding_PHone"`
	Mail         string `gorm:"column:Mail"`
}

type UserMark struct {
	UserId  int64  `gorm:"column:userid;primary_key"`
	Content string `gorm:"column:content"`
}
