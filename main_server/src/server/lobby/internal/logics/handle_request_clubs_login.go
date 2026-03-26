package logics

import (
	"encoding/json"
	"server/lobby/components"
	"server/lobby/managers"
	"server/msg"
	"server/utilities"
	"server/utilities/redis_data"
	"strconv"

	"github.com/mlange-42/ark/ecs"
	"github.com/name5566/leaf/gate"
	"github.com/name5566/leaf/log"

	"google.golang.org/protobuf/proto"
)

// 俱乐部登录错误码 (对应 Lua PubErrCode.Login)
const (
	LoginSuccess         = 0  // 成功
	LoginUserIdErr       = 1  // 玩家 ID 不正确
	LoginNoClub          = 2  // 没有找到俱乐部
	LoginGroupErr        = 3  // 玩家分组与俱乐部分组不一致
	LoginInOtherClub     = 4  // 在其它俱乐部中
	LoginNoClubUser      = 5  // 不是该俱乐部成员
	LoginIsMaintenance   = 6  // 游戏服维护中
	LoginUserInBlackList = 7  // 玩家在黑名单
	LoginIPInBlackList   = 8  // IP 在黑名单
	LoginGPSInBlackList  = 9  // GPS 在黑名单
	LoginWaitDBReturn    = 10 // 请求过于频繁
	LoginInviteCodeError = 12 // 邀请码错误
)

// 俱乐部身份常量 (对应 Lua Define)
const (
	IdentifyMaster = 1  // 主席
	IdentifyAdmin  = 10 // 管理员
	IdentifyMember = 20 // 普通成员
)

// 俱乐部常量
const (
	MinClubId           = 1000000 // 最小的俱乐部 ID (小于这个就是大厅)
	LoginRequestTimeout = 5       // 登录请求超时时间(秒)
)

// HandleRequestClubsLogin 处理俱乐部登录请求
// 对应 Lua MsgClient.OnClubSLogOnReq
func HandleRequestClubsLogin(args []interface{}) {
	message := args[0].(*msg.ClubSLogOnReq)
	agent := args[1].(gate.Agent)

	us := agent.UserData().(*UserSession)

	// 获取用户信息
	userInfoMap := ecs.NewMap[components.EcsComponentUserInfo](us.MyEcsWorldUser)
	userInfo := userInfoMap.Get(us.MyEntityUser)

	userId := 0
	if userInfo.UserId != "" {
		userId, _ = strconv.Atoi(userInfo.UserId)
	}
	userGroupId := userInfo.GroupId
	clubId := utilities.Int32PointerToInt(message.NClubId)
	inviteCode := message.GetNInviteCode()

	log.Debug("My: HandleRequestClubsLogin 收到登录请求 userId=%d clubId=%d groupId=%d inviteCode=%s",
		userId, clubId, userGroupId, inviteCode)

	// 特殊情况：clubId == -1 时，大厅和俱乐部都不登录，直接返回成功
	if clubId == -1 {
		sendClubLoginSuccess(agent, nil, 0)
		log.Debug("My: HandleRequestClubsLogin clubId=-1，不登录俱乐部，直接返回成功")
		return
	}

	// 如果 clubId == 0，登录大厅（使用 groupId 作为 clubId）
	if clubId == 0 {
		clubId = userGroupId
		log.Debug("My: HandleRequestClubsLogin clubId=0，登录大厅，使用 groupId=%d 作为 clubId", clubId)
	}

	// ========== 重连判断 ==========
	// 获取用户当前在线的俱乐部 ID
	userOnlineClubId := managers.GetUserOnlineClubId(userId)
	if userOnlineClubId != 0 {
		log.Debug("My: HandleRequestClubsLogin 用户 %d 当前在俱乐部 %d 中", userId, userOnlineClubId)

		if userOnlineClubId == clubId {
			// 同一个俱乐部，断线重连，直接返回场景数据
			log.Debug("My: HandleRequestClubsLogin 用户 %d 断线重连，回到俱乐部 %d", userId, clubId)
			scene, err := buildClubScene(agent, clubId, userId, userGroupId)
			if err != nil {
				sendClubLoginError(agent, LoginNoClub, "get club fail")
				return
			}
			sendClubLoginSuccess(agent, scene, 0)
			return
		} else {
			// 不同俱乐部，需要先离开旧俱乐部
			log.Debug("My: HandleRequestClubsLogin 用户 %d 切换俱乐部，从 %d 切换到 %d",
				userId, userOnlineClubId, clubId)
			// 清除旧的在线俱乐部记录
			managers.ClearUserOnlineClub(userId)
		}
	}

	// ========== 请求频率检查 ==========
	if !managers.CheckLoginRequestFrequency(userId, LoginRequestTimeout) {
		sendClubLoginError(agent, LoginWaitDBReturn, "too frequently, waiting last request")
		return
	}

	// ========== 获取俱乐部信息并校验 ==========
	clubScene, err := managers.GetClubSceneData(clubId)
	if err != nil || clubScene == nil {
		log.Debug("My: HandleRequestClubsLogin 俱乐部 %d 不存在", clubId)
		managers.ClearLoginRequestRecord(userId)
		sendClubLoginError(agent, LoginNoClub, "club not found")
		return
	}

	// 校验分组是否一致
	if clubScene.GroupId != userGroupId {
		log.Debug("My: HandleRequestClubsLogin 用户分组 %d 与俱乐部分组 %d 不一致",
			userGroupId, clubScene.GroupId)
		managers.ClearLoginRequestRecord(userId)
		sendClubLoginError(agent, LoginGroupErr, "group mismatch")
		return
	}

	// ========== 调用存储过程验证登录 ==========
	loginResult, err := managers.GetClubUserLoginData(clubId, userId, inviteCode)
	if err != nil {
		log.Error("My: HandleRequestClubsLogin 调用存储过程失败: %v", err)
		managers.ClearLoginRequestRecord(userId)
		sendClubLoginError(agent, LoginNoClub, "db error")
		return
	}

	if loginResult == nil {
		log.Error("My: HandleRequestClubsLogin 存储过程返回空")
		managers.ClearLoginRequestRecord(userId)
		sendClubLoginError(agent, LoginNoClub, "db error")
		return
	}

	// 根据存储过程返回的结果码处理
	// nRlt: 1=成功, 4=封禁, 5=不是成员
	if loginResult.Rlt != 1 {
		managers.ClearLoginRequestRecord(userId)
		switch loginResult.Rlt {
		case 4:
			// 用户被封禁
			log.Debug("My: HandleRequestClubsLogin 用户 %d 被封禁至 %s", userId, loginResult.EndTime)
			sendClubLoginError(agent, LoginUserInBlackList, "user in blacklist")
		case 5:
			// 用户不是成员
			log.Debug("My: HandleRequestClubsLogin 用户 %d 不是俱乐部 %d 成员", userId, clubId)
			sendClubLoginError(agent, LoginNoClubUser, "not club member")
		default:
			log.Debug("My: HandleRequestClubsLogin 俱乐部登录失败 nRlt=%d", loginResult.Rlt)
			sendClubLoginError(agent, int32(loginResult.Rlt), "club login fail")
		}
		return
	}

	// 登录成功
	clubUser := loginResult.UserData

	// ========== 构建场景并返回 ==========
	scene, err := buildClubSceneFromData(agent, clubScene, clubUser, userId)
	if err != nil {
		managers.ClearLoginRequestRecord(userId)
		sendClubLoginError(agent, LoginNoClub, "build scene fail")
		return
	}

	// 设置用户在线俱乐部
	managers.SetUserOnlineClubId(userId, clubId)

	// 清除请求记录
	managers.ClearLoginRequestRecord(userId)

	// 发送成功响应
	sendClubLoginSuccess(agent, scene, int32(loginResult.IfBinging))
	log.Debug("My: HandleRequestClubsLogin 用户 %d 登录俱乐部 %d 成功", userId, clubId)
}

// sendClubLoginError 发送登录错误响应
func sendClubLoginError(agent gate.Agent, code int32, errStr string) {
	response := &msg.ClubSLogOnResp{
		NRlt:    proto.Int32(code),
		SErrStr: proto.String(errStr),
	}
	agent.WriteMsg(response)
	log.Debug("My: HandleRequestClubsLogin 返回错误 code=%d msg=%s", code, errStr)
}

// sendClubLoginSuccess 发送登录成功响应
func sendClubLoginSuccess(agent gate.Agent, scene *msg.ClubSScene, ifBinging int32) {
	response := &msg.ClubSLogOnResp{
		NRlt:      proto.Int32(LoginSuccess),
		SErrStr:   proto.String("success"),
		TScence:   scene,
		IfBinging: proto.Int32(ifBinging),
	}
	agent.WriteMsg(response)
}

// buildClubScene 从数据库构建俱乐部场景数据 (断线重连时使用)
func buildClubScene(agent gate.Agent, clubId, userId, userGroupId int) (*msg.ClubSScene, error) {
	// 获取俱乐部信息
	clubScene, err := managers.GetClubSceneData(clubId)
	if err != nil || clubScene == nil {
		return nil, err
	}

	// 调用存储过程获取用户在俱乐部的信息
	loginResult, err := managers.GetClubUserLoginData(clubId, userId, "")
	if err != nil || loginResult == nil || loginResult.Rlt != 1 {
		return nil, err
	}

	return buildClubSceneFromData(agent, clubScene, loginResult.UserData, userId)
}

// buildClubSceneFromData 从已有数据构建俱乐部场景
func buildClubSceneFromData(agent gate.Agent, clubScene *managers.ClubSceneData, clubUser *managers.ClubUserData, userId int) (*msg.ClubSScene, error) {
	us := agent.UserData().(*UserSession)
	userInfoMap := ecs.NewMap[components.EcsComponentUserInfo](us.MyEcsWorldUser)
	userInfo := userInfoMap.Get(us.MyEntityUser)

	// 处理 clubId (大厅的 clubId 转换为 0)
	displayClubId := clubScene.ClubId
	if displayClubId < MinClubId {
		displayClubId = 0
	}

	// 构建 tMyself
	myself := &msg.ClubSUser{
		NUserId:           proto.Int32(int32(clubUser.UserId)),
		SFaceId:           proto.String(clubUser.FaceId),
		SName:             proto.String(clubUser.Name),
		NSex:              proto.Int32(int32(clubUser.Sex)),
		NClubId:           proto.Int32(int32(clubScene.ClubId)),
		SShopAcc:          proto.String(clubUser.ShopAcc),
		NIdentify:         proto.Int32(int32(clubUser.Identify)),
		NContribution:     proto.Float64(clubUser.Contribution),
		SPower:            proto.String(clubUser.Power),
		NGold:             proto.Float64(clubUser.Gold),
		NClubGold:         proto.Float64(clubUser.ClubGold),
		NWeekCount:        proto.Int32(0), // TODO: 从 Redis 获取
		NGoldContribution: proto.Float64(0),
	}

	// 获取主席信息
	masterData, _ := managers.GetClubMasterData(clubScene.MasterId)
	var masterInfo *msg.ClubSUser
	if masterData != nil {
		masterInfo = &msg.ClubSUser{
			NUserId:  proto.Int32(int32(masterData.UserId)),
			SFaceId:  proto.String(masterData.FaceId),
			SName:    proto.String(masterData.Name),
			NSex:     proto.Int32(int32(masterData.Sex)),
			NClubId:  proto.Int32(int32(clubScene.ClubId)),
			SShopAcc: proto.String(masterData.ShopAcc),
		}
	}

	// 获取俱乐部配置
	clubConfig := redis_data.GetClubConfig(userInfo.GroupId)
	clubConfigJson := "{}"
	if clubConfig != nil {
		configBytes, _ := json.Marshal(clubConfig)
		clubConfigJson = string(configBytes)
	}

	scene := &msg.ClubSScene{
		NClubId:                  proto.Int32(int32(displayClubId)),
		SClubName:                proto.String(clubScene.ClubName),
		NClubGold:                proto.Float64(clubScene.ClubGold),
		TMyself:                  myself,
		NIncome:                  proto.Float64(0),
		NTodayIncome:             proto.Float64(0),
		NMaxUserCnt:              proto.Int32(int32(clubScene.MaxUserCnt)),
		NClubTax:                 proto.Int32(int32(clubScene.ClubTax)),
		NInsuranceTax:            proto.Int32(int32(clubScene.InsuranceTax)),
		NCanSearch:               proto.Int32(int32(clubScene.CanSearch)),
		NCanApply:                proto.Int32(int32(clubScene.CanApply)),
		TMasterInfo:              masterInfo,
		IsUseGold:                proto.Bool(clubScene.IsUseGold),
		IsUserClubGold:           proto.Bool(true),
		NGold:                    proto.Float64(0),
		NGoldIncome:              proto.Float64(0),
		NGoldTodayIncome:         proto.Float64(0),
		SClubConfig:              proto.String(clubConfigJson),
		NAdertisementGoldLeftCnt: proto.Int32(0),
	}

	return scene, nil
}
