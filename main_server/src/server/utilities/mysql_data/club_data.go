package mysql_data

import (
	"server/utilities"

	"github.com/name5566/leaf/log"
)

// UserClubItemDB 用户俱乐部列表数据库查询结果映射
// 对应 Lua 存储过程 Club_GetUserClub(nUserId) 的返回结果
type UserClubItemDB struct {
	ClubId   int    `gorm:"column:ClubId"`   // 俱乐部id
	Identify int    `gorm:"column:Identify"` // 角色: 1:主席 10:管理员 20:普通成员
	ClubName string `gorm:"column:ClubName"` // 俱乐部名称
	MasterId int    `gorm:"column:MasterId"` // 主席id
}

// QueryUserClubList 查询用户的俱乐部列表
// 对应 Lua: call Club_GetUserClub(nUserId)
// 数据库: djh_accountsDB
func QueryUserClubList(userId int) ([]UserClubItemDB, error) {
	db := utilities.SingletonMySQL()
	if db == nil {
		log.Error("My: QueryUserClubList 失败，数据库连接为空")
		return nil, nil
	}

	var rows []UserClubItemDB

	// 使用 GORM 链式调用，对应存储过程 Club_GetUserClub 的 SQL
	result := db.Table("djh_accountsdb.clubuser AS a").
		Select("a.ClubId, a.Identify, b.ClubName, b.MasterId").
		Joins("INNER JOIN djh_accountsdb.club AS b ON a.ClubId = b.ClubId").
		Where("a.UserId = ?", userId).
		Find(&rows)

	if result.Error != nil {
		log.Error("My: QueryUserClubList 查询失败: %v", result.Error)
		return nil, result.Error
	}

	log.Debug("My: QueryUserClubList 查询用户 %d 的俱乐部列表，共 %d 条记录", userId, len(rows))
	return rows, nil
}

// ClubDetailDB 俱乐部详细信息数据库映射
type ClubDetailDB struct {
	ClubId       int     `gorm:"column:ClubId"`       // 俱乐部ID
	ClubName     string  `gorm:"column:ClubName"`     // 俱乐部名称
	MasterId     int     `gorm:"column:MasterId"`     // 主席ID
	GroupId      int     `gorm:"column:GroupId"`      // 分组ID
	ClubGold     float64 `gorm:"column:ClubGold"`     // 俱乐部币
	MaxUserCnt   int     `gorm:"column:MaxUserCnt"`   // 最大成员数
	ClubTax      int     `gorm:"column:ClubTax"`      // 服务费分成
	InsuranceTax int     `gorm:"column:InsuranceTax"` // 保险分成
	CanSearch    int     `gorm:"column:CanSearch"`    // 是否可搜索
	CanApply     int     `gorm:"column:CanApply"`     // 是否可申请
	IsUseGold    int     `gorm:"column:IsUseGold"`    // 是否使用金币
}

// QueryClubDetail 查询俱乐部详情
func QueryClubDetail(clubId int) (*ClubDetailDB, error) {
	db := utilities.SingletonMySQL()
	if db == nil {
		log.Error("My: QueryClubDetail 失败，数据库连接为空")
		return nil, nil
	}

	var club ClubDetailDB
	result := db.Table("djh_accountsdb.club").
		Where("ClubId = ?", clubId).
		First(&club)

	if result.Error != nil {
		log.Error("My: QueryClubDetail 查询失败: %v", result.Error)
		return nil, result.Error
	}

	log.Debug("My: QueryClubDetail 查询俱乐部 %d 详情成功", clubId)
	return &club, nil
}

// ClubUserLoginDB 俱乐部用户登录信息
// 对应存储过程 Club_UserLogon 的返回结果
// SELECT nCode,nBinging,nRlt,nUserId,sFaceId,sName,nSex,nClubId,nIdentify,nContribution,
//
//	nMemberPower,nClubGoldPower,nTablePower,sShopAcc,nGold,nClubGold,nGroupId,nGoldContribution
type ClubUserLoginDB struct {
	NCode             string  `gorm:"column:nCode"`             // 邀请码
	NBinging          int     `gorm:"column:nBinging"`          // 是否绑定用户
	NRlt              int     `gorm:"column:nRlt"`              // 返回结果码: 1=成功, 2=用户不存在, 4=用户封禁, 5=IP封禁, 6=GPS封禁
	NUserId           int     `gorm:"column:nUserId"`           // 用户ID
	SFaceId           string  `gorm:"column:sFaceId"`           // 头像
	SName             string  `gorm:"column:sName"`             // 昵称
	NSex              int     `gorm:"column:nSex"`              // 性别
	NClubId           int     `gorm:"column:nClubId"`           // 俱乐部ID
	NIdentify         int     `gorm:"column:nIdentify"`         // 身份: 1=主席, 10=管理员, 20=普通成员
	NContribution     float64 `gorm:"column:nContribution"`     // 累计贡献(俱乐部币)
	NMemberPower      int     `gorm:"column:nMemberPower"`      // 成员管理权限
	NClubGoldPower    int     `gorm:"column:nClubGoldPower"`    // 俱乐部币管理权限
	NTablePower       int     `gorm:"column:nTablePower"`       // 开桌权限
	SShopAcc          string  `gorm:"column:sShopAcc"`          // 第三方账号
	NGold             float64 `gorm:"column:nGold"`             // 金币
	NClubGold         float64 `gorm:"column:nClubGold"`         // 俱乐部币
	NGroupId          int     `gorm:"column:nGroupId"`          // 分组ID
	NGoldContribution float64 `gorm:"column:nGoldContribution"` // 累计贡献(金币)
	SCreateTime       string  `gorm:"column:sCreateTime"`       // 加入时间 (RegisTime)
	DEndTime          string  `gorm:"column:dEndTime"`          // 封禁结束时间（nRlt=4/5/6时有效）
}

// QueryClubUserLogin 查询用户登录信息 (Go 代码实现)
// 替代原有的存储过程调用: call Club_UserLogon(nClubId, nUserId, inviteCode)
func QueryClubUserLogin(clubId, userId int, inviteCode string) (*ClubUserLoginDB, error) {
	service := &ClubLoginService{}
	return service.Login(clubId, userId, inviteCode)
}

// ClubMasterInfoDB 俱乐部主席信息
type ClubMasterInfoDB struct {
	UserId  int    `gorm:"column:UserId"`
	FaceId  string `gorm:"column:FaceId"`
	Name    string `gorm:"column:Name"`
	Sex     int    `gorm:"column:Sex"`
	ShopAcc string `gorm:"column:ShopAcc"`
}

// QueryClubMasterInfo 查询俱乐部主席信息
func QueryClubMasterInfo(masterId int) (*ClubMasterInfoDB, error) {
	db := utilities.SingletonMySQL()
	if db == nil {
		log.Error("My: QueryClubMasterInfo 失败，数据库连接为空")
		return nil, nil
	}

	var master ClubMasterInfoDB
	result := db.Table("djh_accountsdb.users").
		Select("UserId, FaceId, Name, Sex, ShopAcc").
		Where("UserId = ?", masterId).
		First(&master)

	if result.Error != nil {
		log.Error("My: QueryClubMasterInfo 查询失败: %v", result.Error)
		return nil, result.Error
	}

	return &master, nil
}

// ClubUserRedDotDB 玩家俱乐部红点数据
type ClubUserRedDotDB struct {
	NApplyCnt     int `gorm:"column:nApplyCnt"`     // 未处理的加入申请
	NInviteCnt    int `gorm:"column:nInviteCnt"`    // 未处理的邀请
	NUnReadCnt    int `gorm:"column:nUnReadCnt"`    // 未读的系统消息
	NUnclaimedCnt int `gorm:"column:nUnclaimedCnt"` // 未领取活动
}

// QueryClubUserRedDot 查询玩家俱乐部红点数据
func QueryClubUserRedDot(userId int) (*ClubUserRedDotDB, error) {
	db := utilities.SingletonMySQL()
	if db == nil {
		log.Error("My: QueryClubUserRedDot 失败，数据库连接为空")
		return nil, nil
	}

	redDot := &ClubUserRedDotDB{}

	tx := db.Begin()
	if tx.Error != nil {
		log.Error("My: QueryClubUserRedDot 开启事务失败 userId=%d err=%v", userId, tx.Error)
		return nil, tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	queryInt := func(query string, args ...interface{}) (int, error) {
		var row struct {
			Value int `gorm:"column:value"`
		}
		result := tx.Raw(query, args...).Scan(&row)
		if result.Error != nil {
			return 0, result.Error
		}
		return row.Value, nil
	}

	var err error
	redDot.NApplyCnt, err = queryInt(
		"SELECT COUNT(*) AS value FROM DJH_RecordDB.ClubApply WHERE UserId = ? AND nStatus = 0",
		userId,
	)
	if err != nil {
		tx.Rollback()
		log.Error("My: QueryClubUserRedDot 查询 nApplyCnt 失败 userId=%d err=%v", userId, err)
		return nil, err
	}

	redDot.NInviteCnt, err = queryInt(
		"SELECT COUNT(*) AS value FROM DJH_RecordDB.ClubInvitation WHERE UserId = ? AND nStatus = 0",
		userId,
	)
	if err != nil {
		tx.Rollback()
		log.Error("My: QueryClubUserRedDot 查询 nInviteCnt 失败 userId=%d err=%v", userId, err)
		return nil, err
	}

	redDot.NUnReadCnt, err = queryInt(
		"SELECT COUNT(*) AS value FROM DJH_RecordDB.ClubUserNotice WHERE UserId = ? AND nType IN (1,4,5) AND HasRead = 0",
		userId,
	)
	if err != nil {
		tx.Rollback()
		log.Error("My: QueryClubUserRedDot 查询 nUnReadCnt 失败 userId=%d err=%v", userId, err)
		return nil, err
	}

	redDot.NUnclaimedCnt, err = queryInt(
		"SELECT COUNT(*) AS value FROM DJH_RecordDB.ActivityAwardRecord WHERE UserId = ? AND GetStatus = 0",
		userId,
	)
	if err != nil {
		tx.Rollback()
		log.Error("My: QueryClubUserRedDot 查询 nUnclaimedCnt 失败 userId=%d err=%v", userId, err)
		return nil, err
	}

	nCnt, err := queryInt(
		"SELECT COUNT(*) AS value FROM DJH_RecordDB.ClubUserSign WHERE UserID = ? AND `time` > DATE_SUB(NOW(), INTERVAL 1 DAY) AND DJH_RecordDB.daydiff(NOW(), `time`) = 0",
		userId,
	)
	if err != nil {
		tx.Rollback()
		log.Error("My: QueryClubUserRedDot 查询 nCnt 失败 userId=%d err=%v", userId, err)
		return nil, err
	}

	if nCnt == 0 {
		nPlayCntMax, err := queryInt(
			"SELECT Award AS value FROM DJH_PlatformDB.ClubUserSignAward WHERE Days = -1",
		)
		if err != nil {
			tx.Rollback()
			log.Error("My: QueryClubUserRedDot 查询 nPlayCntMax 失败 userId=%d err=%v", userId, err)
			return nil, err
		}

		nPlayCntToday, err := queryInt(
			"SELECT IFNULL(DJH_RecordDB.GetClubPlayCntToday(?), 0) AS value",
			userId,
		)
		if err != nil {
			tx.Rollback()
			log.Error("My: QueryClubUserRedDot 查询 nPlayCntToday 失败 userId=%d err=%v", userId, err)
			return nil, err
		}

		if nPlayCntToday >= nPlayCntMax {
			redDot.NUnclaimedCnt++
		}
	}

	bindPhoneAward, err := queryInt(
		"SELECT IFNULL(DJH_RecordDB.BindPhoneAward(?), 0) AS value",
		userId,
	)
	if err != nil {
		tx.Rollback()
		log.Error("My: QueryClubUserRedDot 查询 BindPhoneAward 失败 userId=%d err=%v", userId, err)
		return nil, err
	}
	if bindPhoneAward == 0 {
		redDot.NUnclaimedCnt++
	}

	if err := tx.Commit().Error; err != nil {
		log.Error("My: QueryClubUserRedDot 提交事务失败 userId=%d err=%v", userId, err)
		return nil, err
	}

	return redDot, nil
}
