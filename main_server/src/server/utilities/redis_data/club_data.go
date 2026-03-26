package redis_data

import (
	"context"
	"server/utilities"
	"strconv"
	"time"

	"github.com/name5566/leaf/log"
)

// ClubConfig 俱乐部配置结构
// Redis Key: ClubConfig_Group{groupId}
type ClubConfig struct {
	MaxUserCnt           int    `redis:"nMaxUserCnt"`           // 俱乐部成员上限
	ClubTax              int    `redis:"nClubTax"`              // 俱乐部服务费分成(千分比，如95%填950)
	InsuranceTax         int    `redis:"nInsuranceTax"`         // 俱乐部保险分成(千分比)
	IsNeedAndroidInHall  bool   `redis:"IsNeedAndroidInHall"`   // 大厅桌是否加载机器人
	IsNeedAndroidInClub  bool   `redis:"IsNeedAndroidInClub"`   // 俱乐部桌是否加载机器人
	IsUseGold            bool   `redis:"IsUseGold"`             // 是否使用金币
	IsUserClubGold       bool   `redis:"IsUserClubGold"`        // 是否使用俱乐部币
	IsOpenHall           bool   `redis:"IsOpenHall"`            // 是否开启大厅
	IsOpenClub           bool   `redis:"IsOpenClub"`            // 是否开启俱乐部
	IsCanCreateHallTable bool   `redis:"IsCanCreateHallTable"`  // 玩家是否能创建大厅桌
	UserOpenHallCnt      int    `redis:"nUserOpenHallCnt"`      // 一个玩家可以在大厅开多少张桌子
	UserOpenClubCnt      int    `redis:"nUserOpenClubCnt"`      // 一个玩家可以在一个俱乐部开多少张桌子
	UserCreateClubCnt    int    `redis:"nUserCreateClubCnt"`    // 一个玩家可以创建的俱乐部上限
	UserApplyClubCnt     int    `redis:"nUserApplyClubCnt"`     // 玩家加入俱乐部申请的数量上限
	UserApplyClubGoldCnt int    `redis:"nUserApplyClubGoldCnt"` // 玩家俱乐部币增加退还申请的数量上限
	IsManchu             bool   `redis:"IsManchu"`              // 牌桌满人开关
	ArrOpenGameId        string `redis:"arrOpenGameId"`         // 开放游戏id (JSON数组字符串)
	OperateTime          int    `redis:"nOperateTime"`          // 操作最大时间(秒)，默认15
	AndroidPlayCntMin    int    `redis:"nAndroidPlayCntMin"`    // 机器人最小局数，默认30
	AndroidPlayCntMax    int    `redis:"nAndroidPlayCntMax"`    // 机器人最大局数，默认60
	ArrOddsList          string `redis:"arrOddsList"`           // 保险outs赔率表 (JSON数组)
	InsureNormalType     int    `redis:"nInsureNormalType"`     // 常规保险时的保险类型: 1常规一, 2常规二
}

// GetClubConfig 获取俱乐部配置
func GetClubConfig(groupId int) *ClubConfig {
	cacheKey := "ClubConfig"
	cacheSubKey := strconv.Itoa(groupId)

	// 1. 先从本地缓存获取
	if cached := GetChacheHash(cacheKey, cacheSubKey); cached != nil {
		if config, ok := cached.(*ClubConfig); ok {
			log.Debug("My: GetClubConfig 从本地缓存获取 groupId: %d", groupId)
			return config
		}
	}

	// 2. 从 Redis 获取
	redisClient := utilities.SingletonRedis()
	if redisClient == nil {
		log.Error("My: GetClubConfig 失败，Redis 连接为空")
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	redisKey := "ClubConfig_Group" + strconv.Itoa(groupId)
	data, err := redisClient.HGetAll(ctx, redisKey).Result()
	if err != nil {
		log.Error("My: GetClubConfig Redis HGetAll 失败: %v", err)
		return nil
	}

	if len(data) == 0 {
		log.Debug("My: GetClubConfig 未找到配置 groupId: %d", groupId)
		return nil
	}

	// 3. 解析 Redis Hash 数据
	config := &ClubConfig{
		MaxUserCnt:           parseInt(data["nMaxUserCnt"], 0),
		ClubTax:              parseInt(data["nClubTax"], 0),
		InsuranceTax:         parseInt(data["nInsuranceTax"], 0),
		IsNeedAndroidInHall:  parseBool(data["IsNeedAndroidInHall"]),
		IsNeedAndroidInClub:  parseBool(data["IsNeedAndroidInClub"]),
		IsUseGold:            parseBool(data["IsUseGold"]),
		IsUserClubGold:       parseBool(data["IsUserClubGold"]),
		IsOpenHall:           parseBool(data["IsOpenHall"]),
		IsOpenClub:           parseBool(data["IsOpenClub"]),
		IsCanCreateHallTable: parseBool(data["IsCanCreateHallTable"]),
		UserOpenHallCnt:      parseInt(data["nUserOpenHallCnt"], 0),
		UserOpenClubCnt:      parseInt(data["nUserOpenClubCnt"], 0),
		UserCreateClubCnt:    parseInt(data["nUserCreateClubCnt"], 0),
		UserApplyClubCnt:     parseInt(data["nUserApplyClubCnt"], 0),
		UserApplyClubGoldCnt: parseInt(data["nUserApplyClubGoldCnt"], 0),
		IsManchu:             parseBool(data["IsManchu"]),
		ArrOpenGameId:        data["arrOpenGameId"],
		OperateTime:          parseInt(data["nOperateTime"], 15),
		AndroidPlayCntMin:    parseInt(data["nAndroidPlayCntMin"], 30),
		AndroidPlayCntMax:    parseInt(data["nAndroidPlayCntMax"], 60),
		ArrOddsList:          data["arrOddsList"],
		InsureNormalType:     parseInt(data["nInsureNormalType"], 0),
	}

	// 4. 保存到本地缓存
	SetChacheHash(cacheKey, cacheSubKey, config)

	log.Debug("My: GetClubConfig 从 Redis 获取并缓存 groupId: %d", groupId)
	return config
}

// parseInt 解析整数，失败返回默认值
func parseInt(s string, defaultVal int) int {
	if s == "" {
		return defaultVal
	}
	val, err := strconv.Atoi(s)
	if err != nil {
		return defaultVal
	}
	return val
}

// parseBool 解析布尔值 (支持 "true", "1", "True" 等)
func parseBool(s string) bool {
	return s == "true" || s == "1" || s == "True" || s == "TRUE"
}
