package components

import "time"

type EcsComponentUserId struct {    // ECS 用户的 ID 组件
	UserId string
}

type EcsComponentUserName struct {    // ECS 用户名组件
	Username string
}


type EcsComponentUserOnlineClubId struct {    // 用户当前在线的时候所处的ClubId, 目前断线重连的时候有使用
	ClubId int
}
type EcsComponentUserInfo struct{
	UserId string
	Username string
	Sex int
	AccountType int // 0 游客 1 正式玩家 2测试
	GroupId int
	ShopId int // 分店
	FaceId string // 账号类型： 账号 1，微信 2 
	Gold int // 金币
	Visitor int // 1 游客  2 非游客
	RegTime time.Time // 注册时间
}
