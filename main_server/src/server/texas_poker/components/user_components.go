package components

type EcsComponentUserId struct {    // ECS 用户的 ID 组件
	UserId string
}

type EcsComponentUserName struct {    // ECS 用户名组件
	Username string
}

type EcsComponentUserInfo struct{
	UserId string
	Username string
	Sex int
	AccountType int
	GroupId int
	ShopId int
}
