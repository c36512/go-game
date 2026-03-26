package mysql_data

import (
	"server/utilities"
	"time"

	"github.com/name5566/leaf/log"
)

// ==================== 登录相关查询结构体 ====================

// UserLocationInfo 用户位置信息
type UserLocationInfo struct {
	GPS string `gorm:"column:LogonPos"`
	IP  string `gorm:"column:Logon_RealIP"`
}

// ConfineInfo 封禁信息
type ConfineInfo struct {
	EndTime *time.Time `gorm:"column:EndTime"`
}

// UserBasicInfo 用户基本信息
type UserBasicInfo struct {
	ChannelID   int    `gorm:"column:ChannelID"`
	FaceID      string `gorm:"column:FaceID"`
	NickName    string `gorm:"column:NickName"`
	Sex         int    `gorm:"column:Sex"`
	ShopAccount string `gorm:"column:ShopAccount"`
	InviteCode  string `gorm:"column:InviteCode"`
	RegisTime   string `gorm:"column:RegisTime"`
}

// ClubUserPermission 俱乐部用户权限
type ClubUserPermission struct {
	Identify      int `gorm:"column:Identify"`
	MemberPower   int `gorm:"column:MemberPower"`
	ClubGoldPower int `gorm:"column:ClubGoldPower"`
	TablePower    int `gorm:"column:TablePower"`
}

// UserTreasure 用户财富
type UserTreasure struct {
	Count float64 `gorm:"column:Count"`
}

// UserContribution 用户贡献度
type UserContribution struct {
	Contribution float64 `gorm:"column:Contribution"`
}

// GroupInfo 分组信息
type GroupInfo struct {
	GroupId int `gorm:"column:Id"`
}

// ==================== 登录相关查询函数 ====================

// QueryUserLocationInfo 查询用户位置信息 (GPS/IP)
func QueryUserLocationInfo(userId int) (*UserLocationInfo, error) {
	db := utilities.SingletonMySQL()
	if db == nil {
		log.Error("My: QueryUserLocationInfo 失败，数据库连接为空")
		return nil, nil
	}

	var info UserLocationInfo
	result := db.Table("DJH_AccountsDB.Accounts_InFo").
		Select("LogonPos, Logon_RealIP").
		Where("UserID = ?", userId).
		First(&info)

	if result.Error != nil {
		if result.RowsAffected == 0 {
			return nil, nil
		}
		log.Error("My: QueryUserLocationInfo 查询失败: %v", result.Error)
		return nil, result.Error
	}

	return &info, nil
}

// QueryUserConfine 查询用户封禁状态 (ConfineType=1)
// 返回 nil 表示未封禁
func QueryUserConfine(userId int) (*ConfineInfo, error) {
	db := utilities.SingletonMySQL()
	if db == nil {
		log.Error("My: QueryUserConfine 失败，数据库连接为空")
		return nil, nil
	}

	var info ConfineInfo
	result := db.Table("DJH_AccountsDB.User_Confine").
		Select("EndTime").
		Where("Other = ? AND ConfineType = 1", userId).
		First(&info)

	if result.Error != nil || result.RowsAffected == 0 {
		return nil, nil
	}

	return &info, nil
}

// QueryIPConfine 查询 IP 封禁状态 (ConfineType=3)
func QueryIPConfine(ip string) (*ConfineInfo, error) {
	if ip == "" {
		return nil, nil
	}

	db := utilities.SingletonMySQL()
	if db == nil {
		log.Error("My: QueryIPConfine 失败，数据库连接为空")
		return nil, nil
	}

	var info ConfineInfo
	result := db.Table("DJH_AccountsDB.User_Confine").
		Select("EndTime").
		Where("Other = ? AND ConfineType = 3", ip).
		First(&info)

	if result.Error != nil || result.RowsAffected == 0 {
		return nil, nil
	}

	return &info, nil
}

// QueryGPSConfine 查询 GPS 封禁状态 (ConfineType=4)
func QueryGPSConfine(gps string) (*ConfineInfo, error) {
	if gps == "" {
		return nil, nil
	}

	db := utilities.SingletonMySQL()
	if db == nil {
		log.Error("My: QueryGPSConfine 失败，数据库连接为空")
		return nil, nil
	}

	var info ConfineInfo
	result := db.Table("DJH_AccountsDB.User_Confine").
		Select("EndTime").
		Where("Other = ? AND ConfineType = 4", gps).
		First(&info)

	if result.Error != nil || result.RowsAffected == 0 {
		return nil, nil
	}

	return &info, nil
}

// DeleteExpiredConfine 删除过期的封禁记录
func DeleteExpiredConfine(other string, confineType int) error {
	db := utilities.SingletonMySQL()
	if db == nil {
		return nil
	}

	result := db.Exec("DELETE FROM djh_accountsdb.user_confine WHERE Other = ? AND ConfineType = ?",
		other, confineType)

	if result.Error != nil {
		log.Error("My: DeleteExpiredConfine 删除失败: %v", result.Error)
		return result.Error
	}

	log.Debug("My: DeleteExpiredConfine 删除过期封禁记录 other=%s type=%d", other, confineType)
	return nil
}

// QueryUserBasicInfo 查询用户基本信息
func QueryUserBasicInfo(userId int) (*UserBasicInfo, error) {
	db := utilities.SingletonMySQL()
	if db == nil {
		log.Error("My: QueryUserBasicInfo 失败，数据库连接为空")
		return nil, nil
	}

	var info UserBasicInfo
	result := db.Table("djh_accountsdb.accounts_info").
		Select("ChannelID, FaceID, NickName, Sex, ShopAccount, InviteCode, RegisTime").
		Where("UserID = ?", userId).
		First(&info)

	if result.Error != nil {
		if result.RowsAffected == 0 {
			return nil, nil
		}
		log.Error("My: QueryUserBasicInfo 查询失败: %v", result.Error)
		return nil, result.Error
	}

	return &info, nil
}

// QueryClubUserPermission 查询用户在俱乐部中的权限
func QueryClubUserPermission(clubId, userId int) (*ClubUserPermission, error) {
	db := utilities.SingletonMySQL()
	if db == nil {
		log.Error("My: QueryClubUserPermission 失败，数据库连接为空")
		return nil, nil
	}

	var perm ClubUserPermission
	result := db.Table("djh_accountsdb.clubuser").
		Select("Identify, MemberPower, ClubGoldPower, TablePower").
		Where("ClubId = ? AND UserId = ?", clubId, userId).
		First(&perm)

	if result.Error != nil || result.RowsAffected == 0 {
		return nil, nil
	}

	return &perm, nil
}

// QueryClubTablePower 查询俱乐部开桌权限 (大厅用)
func QueryClubTablePower(clubId int) (int, error) {
	db := utilities.SingletonMySQL()
	if db == nil {
		log.Error("My: QueryClubTablePower 失败，数据库连接为空")
		return 0, nil
	}

	var power struct {
		TablePower int `gorm:"column:TablePower"`
	}
	result := db.Table("djh_accountsdb.club").
		Select("TablePower").
		Where("ClubId = ?", clubId).
		Limit(1).
		First(&power)

	if result.Error != nil || result.RowsAffected == 0 {
		return 0, nil
	}

	return power.TablePower, nil
}

// QueryUserGold 查询用户金币 (ItemID=1)
func QueryUserGold(userId int) (float64, error) {
	db := utilities.SingletonMySQL()
	if db == nil {
		return 0, nil
	}

	var treasure UserTreasure
	result := db.Table("djh_accountsdb.accounts_treasure").
		Select("Count").
		Where("UserID = ? AND Type = 1 AND ItemID = 1", userId).
		First(&treasure)

	if result.Error != nil || result.RowsAffected == 0 {
		return 0, nil
	}

	return treasure.Count, nil
}

// QueryUserClubGold 查询用户俱乐部币
func QueryUserClubGold(userId, clubId int) (float64, error) {
	db := utilities.SingletonMySQL()
	if db == nil {
		return 0, nil
	}

	var treasure UserTreasure
	result := db.Table("djh_accountsdb.accounts_treasure").
		Select("Count").
		Where("UserID = ? AND Type = 1 AND ItemID = ?", userId, clubId).
		First(&treasure)

	if result.Error != nil || result.RowsAffected == 0 {
		return 0, nil
	}

	return treasure.Count, nil
}

// QueryUserContribution 查询用户贡献度 (俱乐部币)
func QueryUserContribution(clubId, userId, itemId int) (float64, error) {
	db := utilities.SingletonMySQL()
	if db == nil {
		return 0, nil
	}

	var contrib struct {
		Total float64 `gorm:"column:total"`
	}
	result := db.Table("djh_recorddb.clubusercontribution").
		Select("SUM(Contribution) as total").
		Where("ClubId = ? AND UserId = ? AND ItemId = ?", clubId, userId, itemId).
		First(&contrib)

	if result.Error != nil {
		return 0, nil
	}

	return contrib.Total, nil
}

// QueryUserGroupId 查询用户分组ID
func QueryUserGroupId(channelId int) (int, error) {
	db := utilities.SingletonMySQL()
	if db == nil {
		return 0, nil
	}

	var group GroupInfo
	result := db.Table("djh_webdb.group").
		Select("Id").
		Where("Id = ?", channelId).
		First(&group)

	if result.Error != nil || result.RowsAffected == 0 {
		return 0, nil
	}

	return group.GroupId, nil
}

// UpdateUserInviteCode 更新用户邀请码
func UpdateUserInviteCode(userId int, inviteCode string) error {
	if inviteCode == "" {
		return nil
	}

	db := utilities.SingletonMySQL()
	if db == nil {
		return nil
	}

	result := db.Exec("UPDATE DJH_AccountsDB.Accounts_InFo SET InviteCode = ? WHERE UserID = ?",
		inviteCode, userId)

	if result.Error != nil {
		log.Error("My: UpdateUserInviteCode 更新失败: %v", result.Error)
		return result.Error
	}

	log.Debug("My: UpdateUserInviteCode 更新用户 %d 邀请码", userId)
	return nil
}
