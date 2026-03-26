package mysql_data

import (
	"fmt"
	"time"

	"github.com/name5566/leaf/log"
)

// ClubLoginService 俱乐部登录服务
// 负责协调多个数据库查询，模拟 Club_UserLogon 存储过程的逻辑
type ClubLoginService struct{}

// Login 执行登录逻辑
// 对应存储过程: Club_UserLogon(nClubId, nUserId, nInviteCode)
func (s *ClubLoginService) Login(clubId, userId int, inviteCodeIn string) (*ClubUserLoginDB, error) {
	log.Debug("My: ClubLoginService.Login 开始处理 userId=%d clubId=%d", userId, clubId)

	// 1. 获取用户位置信息 (GPS, IP)
	location, err := QueryUserLocationInfo(userId)
	if err != nil {
		return nil, err
	}
	// 如果查询不到位置信息，默认空字符串处理，不阻断流程 (参考 SP: SELECT LogonPos,Logon_RealIP INTO sGPS,sIP)
	gps := ""
	ip := ""
	if location != nil {
		gps = location.GPS
		ip = location.IP
	}

	// 2. 检查用户封禁 (ConfineType=1)
	if err := s.checkConfine(userId, "", "", 1); err != nil {
		return s.createErrorResult(4, err.Error()), nil
	}

	// 3. 检查 IP 封禁 (ConfineType=3)
	if ip != "" {
		if err := s.checkConfine(userId, ip, "", 3); err != nil {
			return s.createErrorResult(5, err.Error()), nil
		}
	}

	// 4. 检查 GPS 封禁 (ConfineType=4)
	if gps != "" {
		if err := s.checkConfine(userId, "", gps, 4); err != nil {
			return s.createErrorResult(6, err.Error()), nil
		}
	}

	// 5. 获取用户基本信息
	basicInfo, err := QueryUserBasicInfo(userId)
	if err != nil {
		return nil, err
	}
	if basicInfo == nil || basicInfo.FaceID == "" {
		// 对应 SP: IF ISNULL(sFaceId) THEN SET nRlt = 2
		return s.createErrorResult(2, ""), nil
	}

	// 初始化返回结果
	result := &ClubUserLoginDB{
		NRlt:     1, // 默认为成功
		NUserId:  userId,
		SFaceId:  basicInfo.FaceID,
		SName:    basicInfo.NickName,
		NSex:     basicInfo.Sex,
		NClubId:  clubId,
		SShopAcc: basicInfo.ShopAccount,
	}

	// 6. 俱乐部相关逻辑
	if clubId > 0 {
		// 查询用户在俱乐部的权限
		perm, err := QueryClubUserPermission(clubId, userId)
		if err != nil {
			return nil, err
		}

		if perm == nil {
			// nRecordCount = 0的情况，权限全为0
			result.NIdentify = 0
			result.NMemberPower = 0
			result.NClubGoldPower = 0
			result.NTablePower = 0
		} else {
			result.NIdentify = perm.Identify
			result.NMemberPower = perm.MemberPower
			result.NClubGoldPower = perm.ClubGoldPower
			result.NTablePower = perm.TablePower

			// 查询俱乐部币 (Accounts_Treasure Type=1, ItemID=nClubId)
			clubGold, err := QueryUserClubGold(userId, clubId)
			if err != nil {
				return nil, err
			}
			result.NClubGold = clubGold

			// 查询贡献度
			contrib, err := QueryUserContribution(clubId, userId, clubId)
			if err != nil {
				return nil, err
			}
			result.NContribution = contrib

			// 查询金币贡献度 (ItemId=1)
			goldContrib, err := QueryUserContribution(clubId, userId, 1)
			if err != nil {
				return nil, err
			}
			result.NGoldContribution = goldContrib
		}
	} else {
		
		tablePower, err := QueryClubTablePower(clubId)
		if err != nil {
			return nil, err
		}
		result.NTablePower = tablePower
	}

	// 7. 查询 GroupId (通过 ChannelID 查询)
	groupId, err := QueryUserGroupId(basicInfo.ChannelID)
	if err != nil {
		return nil, err
	}
	result.NGroupId = groupId

	// 8. 查询用户金币 (ItemID=1)
	gold, err := QueryUserGold(userId)
	if err != nil {
		return nil, err
	}
	result.NGold = gold

	// 9. 处理邀请码
	if inviteCodeIn != "" {
		if err := UpdateUserInviteCode(userId, inviteCodeIn); err != nil {
			return nil, err
		}

		info, err := QueryUserBasicInfo(userId)
		if err == nil && info != nil {
			basicInfo.InviteCode = info.InviteCode
			basicInfo.RegisTime = info.RegisTime
		}
	} else {
		// 如果没有更新，使用之前查出来的 basicInfo
	}

	// 10. 设置绑定信息
	if basicInfo.InviteCode != "" {
		result.NBinging = 1
		result.NCode = basicInfo.InviteCode
	}
	result.SCreateTime = basicInfo.RegisTime // SP 中命名为 nCreateTime，但实际是 RegisTime

	log.Debug("My: ClubLoginService.Login 完成 nRlt=1 userId=%d", userId)
	return result, nil
}

// checkConfine 检查封禁状态
// 返回 error 表示被封禁，error message 为封禁结束时间
func (s *ClubLoginService) checkConfine(userId int, ip string, gps string, confineType int) error {
	var info *ConfineInfo
	var err error
	var otherStr string

	switch confineType {
	case 1:
		info, err = QueryUserConfine(userId)
		otherStr = fmt.Sprintf("%d", userId)
	case 3:
		info, err = QueryIPConfine(ip)
		otherStr = ip
	case 4:
		info, err = QueryGPSConfine(gps)
		otherStr = gps
	}

	if err != nil {
		return err // 数据库错误
	}

	if info != nil && info.EndTime != nil {
		// 检查是否过期
		now := time.Now()
		if info.EndTime.Before(now) {
			// 已过期，删除记录
			_ = DeleteExpiredConfine(otherStr, confineType)
			return nil
		} else {
			// 未过期，被封禁
			return fmt.Errorf("%s", info.EndTime.Format("2006-01-02 15:04:05"))
		}
	}

	return nil
}

// createErrorResult 创建错误返回结果
func (s *ClubLoginService) createErrorResult(nRlt int, endTime string) *ClubUserLoginDB {
	return &ClubUserLoginDB{
		NRlt:     nRlt,
		DEndTime: endTime,
	}
}
