package managers

import (
	"fmt"
	"server/utilities/mysql_data"
	"sync"
	"time"

	"github.com/name5566/leaf/log"
)

type ClubItem struct {
	ClubId   int    // 俱乐部ID
	Identify int    // 角色: 1:主席 10:管理员 20:普通成员
	ClubName string // 俱乐部名称
	MasterId int    // 主席ID
}

// ClubRedDotItem 玩家红点数据
type ClubRedDotItem struct {
	Type  int // 红点类型
	Count int // 红点数量
}

// GetUserClubList 获取指定用户的俱乐部列表（优先从缓存获取）
func GetUserClubList(userId int) []ClubItem {
	rwMutex.RLock()
	if cached, ok := userClubListCache[userId]; ok {
		rwMutex.RUnlock()
		log.Debug("My: [ClubManager] 用户 %d 的俱乐部列表从缓存获取，共 %d 条", userId, len(cached))
		return cached
	}
	rwMutex.RUnlock()

	// 缓存未命中，从数据库查询
	return loadUserClubList(userId)
}

// loadUserClubList 从数据库加载用户的俱乐部列表并缓存
func loadUserClubList(userId int) []ClubItem {
	rows, err := mysql_data.QueryUserClubList(userId)
	if err != nil {
		log.Error("My: [ClubManager] 用户 %d 俱乐部列表查询失败: %v", userId, err)
		return nil
	}

	// 转换 DB 结构体为业务结构体
	clubList := make([]ClubItem, 0, len(rows))
	for _, row := range rows {
		item := ClubItem{
			ClubId:   row.ClubId,
			Identify: row.Identify,
			ClubName: row.ClubName,
			MasterId: row.MasterId,
		}
		clubList = append(clubList, item)
	}

	// 写入缓存
	rwMutex.Lock()
	userClubListCache[userId] = clubList
	rwMutex.Unlock()

	log.Debug("My: [ClubManager] 用户 %d 的俱乐部列表加载完成，共 %d 条", userId, len(clubList))
	return clubList
}

// RefreshUserClubList 刷新指定用户的俱乐部列表缓存
func RefreshUserClubList(userId int) []ClubItem {
	return loadUserClubList(userId)
}

// ClearUserClubListCache 清除指定用户的俱乐部列表缓存
func ClearUserClubListCache(userId int) {
	rwMutex.Lock()
	delete(userClubListCache, userId)
	rwMutex.Unlock()
	log.Debug("My: [ClubManager] 用户 %d 的俱乐部列表缓存已清除", userId)
}

// ClearAllUserClubListCache 清除所有用户的俱乐部列表缓存
func ClearAllUserClubListCache() {
	rwMutex.Lock()
	userClubListCache = make(map[int][]ClubItem)
	rwMutex.Unlock()
	log.Debug("My: [ClubManager] 所有用户的俱乐部列表缓存已清除")
}

// ==================== 用户在线俱乐部管理 ====================
// GetUserOnlineClubId 获取用户当前在线的俱乐部 ID
// 返回 0 表示用户不在任何俱乐部中
func GetUserOnlineClubId(userId int) int {
	onlineClubMutex.RLock()
	defer onlineClubMutex.RUnlock()
	return userOnlineClubCache[userId]
}

// SetUserOnlineClubId 设置用户当前在线的俱乐部 ID
func SetUserOnlineClubId(userId, clubId int) {
	onlineClubMutex.Lock()
	defer onlineClubMutex.Unlock()
	if clubId == 0 {
		delete(userOnlineClubCache, userId)
	} else {
		userOnlineClubCache[userId] = clubId
	}
	log.Debug("My: [ClubManager] 设置用户 %d 在线俱乐部为 %d", userId, clubId)
}

// ClearUserOnlineClub 清除用户在线俱乐部
func ClearUserOnlineClub(userId int) {
	onlineClubMutex.Lock()
	defer onlineClubMutex.Unlock()
	delete(userOnlineClubCache, userId)
	log.Debug("My: [ClubManager] 清除用户 %d 在线俱乐部", userId)
}

// ==================== 俱乐部登录请求频率控制 ====================

// 登录请求时间缓存 (key: userId, value: lastRequestTime)
var loginRequestCache = make(map[int]int64)
var loginRequestMutex sync.RWMutex

// CheckLoginRequestFrequency 检查登录请求频率
// 返回 true 表示可以继续，false 表示请求过于频繁
func CheckLoginRequestFrequency(userId int, timeoutSeconds int) bool {
	now := time.Now().Unix()

	loginRequestMutex.Lock()
	defer loginRequestMutex.Unlock()

	lastTime, exists := loginRequestCache[userId]
	if exists && now-lastTime < int64(timeoutSeconds) {
		log.Debug("My: [ClubManager] 用户 %d 登录请求过于频繁，距上次请求 %d 秒", userId, now-lastTime)
		return false
	}

	loginRequestCache[userId] = now
	return true
}

// ClearLoginRequestRecord 清除登录请求记录
func ClearLoginRequestRecord(userId int) {
	loginRequestMutex.Lock()
	defer loginRequestMutex.Unlock()
	delete(loginRequestCache, userId)
}

// ==================== 俱乐部场景构建 ====================

// ClubSceneData 俱乐部场景数据
type ClubSceneData struct {
	ClubId       int
	ClubName     string
	ClubGold     float64
	MaxUserCnt   int
	ClubTax      int
	InsuranceTax int
	CanSearch    int
	CanApply     int
	IsUseGold    bool
	GroupId      int
	MasterId     int
}

// ClubUserData 俱乐部用户数据
type ClubUserData struct {
	UserId           int
	FaceId           string
	Name             string
	Sex              int
	Gold             float64
	ClubGold         float64
	Identify         int
	Contribution     float64
	Power            string
	ShopAcc          string
	GoldContribution float64
	CreateTime       string
	IfBinging        int
}

// ClubLoginResult 俱乐部登录结果
type ClubLoginResult struct {
	Rlt       int           // 结果码: 1=成功, 其他=失败
	UserData  *ClubUserData // 用户数据 (仅成功时有值)
	EndTime   string        // 封禁结束时间 (仅 Rlt=4 时有值)
	IfBinging int           // 是否绑定用户
}

// GetClubSceneData 获取俱乐部场景数据
func GetClubSceneData(clubId int) (*ClubSceneData, error) {
	clubDetail, err := mysql_data.QueryClubDetail(clubId)
	if err != nil {
		return nil, err
	}
	if clubDetail == nil {
		return nil, nil
	}

	return &ClubSceneData{
		ClubId:       clubDetail.ClubId,
		ClubName:     clubDetail.ClubName,
		ClubGold:     clubDetail.ClubGold,
		MaxUserCnt:   clubDetail.MaxUserCnt,
		ClubTax:      clubDetail.ClubTax,
		InsuranceTax: clubDetail.InsuranceTax,
		CanSearch:    clubDetail.CanSearch,
		CanApply:     clubDetail.CanApply,
		IsUseGold:    clubDetail.IsUseGold == 1,
		GroupId:      clubDetail.GroupId,
		MasterId:     clubDetail.MasterId,
	}, nil
}

// GetClubUserLoginData 调用存储过程获取俱乐部用户登录数据
// 返回登录结果，包含结果码和用户数据
func GetClubUserLoginData(clubId, userId int, inviteCode string) (*ClubLoginResult, error) {
	userLogin, err := mysql_data.QueryClubUserLogin(clubId, userId, inviteCode)
	if err != nil {
		return nil, err
	}
	if userLogin == nil {
		return nil, nil
	}

	result := &ClubLoginResult{
		Rlt:       userLogin.NRlt,
		EndTime:   userLogin.DEndTime,
		IfBinging: userLogin.NBinging,
	}

	// 只有登录成功 (NRlt=1) 才填充用户数据
	if userLogin.NRlt == 1 {
		// 构建权限字符串 (与 Lua GetUserPower 一致)
		power := buildPowerString(userLogin.NMemberPower, userLogin.NClubGoldPower, userLogin.NTablePower)

		result.UserData = &ClubUserData{
			UserId:           userId,
			FaceId:           userLogin.SFaceId,
			Name:             userLogin.SName,
			Sex:              userLogin.NSex,
			Gold:             userLogin.NGold,
			ClubGold:         userLogin.NClubGold,
			Identify:         userLogin.NIdentify,
			Contribution:     userLogin.NContribution,
			Power:            power,
			ShopAcc:          userLogin.SShopAcc,
			GoldContribution: userLogin.NGoldContribution,
			CreateTime:       userLogin.SCreateTime,
			IfBinging:        userLogin.NBinging,
		}
	}

	return result, nil
}

// buildPowerString 构建权限 JSON 字符串 (对应 Lua GetUserPower)
func buildPowerString(memberPower, clubGoldPower, tablePower int) string {
	return fmt.Sprintf(`[{"nPowerType":1,"isOpen":%t},{"nPowerType":2,"isOpen":%t},{"nPowerType":3,"isOpen":%t}]`,
		memberPower == 1, clubGoldPower == 1, tablePower == 1)
}

// GetClubMasterData 获取俱乐部主席数据
func GetClubMasterData(masterId int) (*ClubUserData, error) {
	masterInfo, err := mysql_data.QueryClubMasterInfo(masterId)
	if err != nil {
		return nil, err
	}
	if masterInfo == nil {
		return nil, nil
	}

	return &ClubUserData{
		UserId:  masterInfo.UserId,
		FaceId:  masterInfo.FaceId,
		Name:    masterInfo.Name,
		Sex:     masterInfo.Sex,
		ShopAcc: masterInfo.ShopAcc,
	}, nil
}

// GetClubUserRedDot 获取玩家红点数据
// 对应 Lua MsgClient.OnClubSUserRedDotReq + OnDBClubUserRedDotRsp 组合逻辑
func GetClubUserRedDot(userId int) ([]ClubRedDotItem, error) {
	row, err := mysql_data.QueryClubUserRedDot(userId)
	if err != nil {
		return nil, err
	}

	if row == nil {
		return make([]ClubRedDotItem, 0), nil
	}

	redDots := make([]ClubRedDotItem, 0, 4)
	redDots = append(redDots, ClubRedDotItem{Type: 1, Count: row.NApplyCnt})
	redDots = append(redDots, ClubRedDotItem{Type: 2, Count: row.NInviteCnt})
	redDots = append(redDots, ClubRedDotItem{Type: 3, Count: row.NUnReadCnt})
	redDots = append(redDots, ClubRedDotItem{Type: 4, Count: row.NUnclaimedCnt})
	return redDots, nil
}
