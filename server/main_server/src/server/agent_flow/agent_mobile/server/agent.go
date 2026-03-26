package server

import (
	"errors"
	"fmt"
	global2 "server/agent_flow/agent_mobile/global"
	"server/agent_flow/common/global"
	"server/agent_flow/model"
	"server/agent_flow/model/common_request"
	"server/agent_flow/utils"

	"time"

	"github.com/name5566/leaf/gate"
	"google.golang.org/protobuf/proto"
	"gorm.io/gorm"

	"server/msg"
)

// AgentInfo 获取代理信息的请求
func AgentInfo(args []interface{}) {
	message := args[0].(*msg.AgentInfoReq) // 收到的消息
	agent := args[1].(gate.Agent)          // 消息的发送者
	fmt.Println("============================================")
	fmt.Println("data:", message)
	userID := message.UserId
	global2.LOG.Debug("My: handle_request_clubs_get_table_list 已响应")
	agentData := model.Agent{}
	err := global2.DB.Model(&model.Agent{}).Where("user_id = ?", userID).First(&agentData).Error
	if err != nil {
		if !errors.Is(gorm.ErrRecordNotFound, err) {
			global2.LOG.Error(err.Error())
			agent.WriteMsg(&msg.ErrorResponse{
				NErrorCode: proto.Int32(1001),
				SErrorText: proto.String(err.Error()),
			})
			return
		}
	}
	//如果是普通会员，则直接返回基础信息
	if agentData.ID == 0 || agentData.Role == model.RoleMember {
		agentInfoResp, errorResponse := getBasicMemberInfo(userID, agentData)
		if errorResponse != nil {
			agent.WriteMsg(errorResponse)
			return
		}
		agent.WriteMsg(agentInfoResp)
		return
	}
	if agentData.Role == model.RoleAgent {
		agentInfoResp, errorResponse := getAgentData(userID, agentData)
		if errorResponse != nil {
			agent.WriteMsg(errorResponse)
			return
		}
		agent.WriteMsg(agentInfoResp)
		return
	}
	//没有匹配到角色，返回一个空返回体
	agent.WriteMsg(&msg.AgentInfoResp{})
	return
}
func getAgentData(userID *int64, agentData model.Agent) (*msg.AgentInfoResp, *msg.ErrorResponse) {
	//查询等级信息
	agentLevelConfigData := model.AgentLevelConfigGlobal{}
	err := global2.DB.Model(&model.AgentLevelConfigGlobal{}).Where("id = ?", agentData.LevelID).First(&agentLevelConfigData).Error
	if err != nil {
		global2.LOG.Error(err.Error())
		return nil, &msg.ErrorResponse{
			NErrorCode: proto.Int32(1002),
			SErrorText: proto.String(err.Error()),
		}
	}
	//升级记录
	agentPromotionRecord := model.AgentPromotionChange{}
	err = global2.DB.Model(&model.AgentPromotionChange{}).Where("user_id = ?", userID).Order("id desc").First(&agentPromotionRecord).Error
	if err != nil {
		if !errors.Is(gorm.ErrRecordNotFound, err) {
			global2.LOG.Error(err.Error())
			return nil, &msg.ErrorResponse{
				NErrorCode: proto.Int32(1003),
				SErrorText: proto.String(err.Error()),
			}
		}
	}
	//如果是在考核中
	assessmentDays := getAssessmentDays(agentPromotionRecord, agentLevelConfigData)

	nextAgentLevelConfigData, err := agentLevelConfigData.NextAgentLevelConfig(global2.DB)
	if err != nil {
		global2.LOG.Error(err.Error())
		return nil, &msg.ErrorResponse{
			NErrorCode: proto.Int32(1004),
			SErrorText: proto.String(err.Error()),
		}
	}
	//查询代理等级周期统计数据
	agentLevelStats := model.AgentLevelStats{}
	err = global2.DB.Model(model.AgentLevelStats{}).Where("user_id = ? and level_id = ?", userID, agentData.LevelID).Order("id desc").First(&agentLevelStats).Error
	if err != nil {
		if !errors.Is(gorm.ErrRecordNotFound, err) {
			global2.LOG.Error(err.Error())
			return nil, &msg.ErrorResponse{
				NErrorCode: proto.Int32(1006),
				SErrorText: proto.String(err.Error()),
			}
		}
	}
	//获取晋升状态
	promotionStatus, assessmentTarget, err := getPromotionStatus(agentLevelStats, agentPromotionRecord, &agentLevelConfigData, nextAgentLevelConfigData)
	if err != nil {
		global2.LOG.Error(err.Error())
		return nil, &msg.ErrorResponse{
			NErrorCode: proto.Int32(1005),
			SErrorText: proto.String(err.Error()),
		}
	}
	agentGetInfo := &msg.AgentInfoResp{
		Level:                proto.Int32(agentLevelConfigData.Level),
		LevelName:            proto.String(agentLevelConfigData.LevelName),
		PromotionStatus:      &promotionStatus,
		CommissionBalance:    &agentData.CommissionBalance,
		AssessmentDays:       proto.Int32(int32(assessmentDays)),
		TargetDays:           &assessmentTarget.AssessmentDays,
		CurrentInviteCount:   &agentLevelStats.InviteCount,
		TargetInviteCount:    &assessmentTarget.TargetInviteCount,
		CurrentHandCardCount: &agentLevelStats.HandCardCount,
		TargetHandCardCount:  &assessmentTarget.TargetHandCardCount,
		CurrentCommission:    &agentLevelStats.CommissionAmount,
		TargetCommission:     &assessmentTarget.TargetCommission,
	}
	return agentGetInfo, nil
}
func getBasicMemberInfo(userId *int64, agentData model.Agent) (*msg.AgentInfoResp, *msg.ErrorResponse) {
	//查询普通会员的等级id
	regularMembersLevelConfig := model.AgentLevelConfigGlobal{}
	err := global2.DB.Model(&model.AgentLevelConfigGlobal{}).Where("type = ?", 0).First(&regularMembersLevelConfig).Error
	if err != nil {
		global2.LOG.Error(err.Error())
		return nil, &msg.ErrorResponse{
			NErrorCode: proto.Int32(10011),
			SErrorText: proto.String(err.Error()),
		}
	}
	//查询第一个等级
	levelConfig := model.AgentLevelConfigGlobal{}
	err = global2.DB.Model(&model.AgentLevelConfigGlobal{}).Where("type !=?", 0).Order("type asc,level asc").First(&levelConfig).Error
	if err != nil {
		global2.LOG.Error(err.Error())
		return nil, &msg.ErrorResponse{
			NErrorCode: proto.Int32(1007),
			SErrorText: proto.String(err.Error()),
		}
	}
	//升级申请记录
	agentPromotionRecord := model.AgentPromotionChange{}
	err = global2.DB.Model(&model.AgentPromotionChange{}).Where("user_id = ?", userId).Order("id desc").First(&agentPromotionRecord).Error
	if err != nil {
		if !errors.Is(gorm.ErrRecordNotFound, err) {
			global2.LOG.Error(err.Error())
			return nil, &msg.ErrorResponse{
				NErrorCode: proto.Int32(1008),
				SErrorText: proto.String(err.Error()),
			}
		}
	}
	assessmentDays := getAssessmentDays(agentPromotionRecord, levelConfig)
	//查询代理等级周期统计数据
	agentLevelStats := model.AgentLevelStats{}
	err = global2.DB.Model(model.AgentLevelStats{}).Where("user_id = ?  and level_id = ?", userId, regularMembersLevelConfig.ID).Order("id desc").First(&agentLevelStats).Error
	if err != nil {
		if !errors.Is(gorm.ErrRecordNotFound, err) {
			global2.LOG.Error(err.Error())
			return nil, &msg.ErrorResponse{
				NErrorCode: proto.Int32(1009),
				SErrorText: proto.String(err.Error()),
			}
		}
	}
	//获取晋升状态
	promotionStatus, assessmentTarget, err := getPromotionStatus(agentLevelStats, agentPromotionRecord, &model.AgentLevelConfigGlobal{}, &levelConfig)
	if err != nil {
		global2.LOG.Error(err.Error())
		return nil, &msg.ErrorResponse{
			NErrorCode: proto.Int32(10010),
			SErrorText: proto.String(err.Error()),
		}
	}
	return &msg.AgentInfoResp{
		Level:                proto.Int32(0),
		LevelName:            proto.String(global2.CONFIG.RegularMemberDisplayName),
		PromotionStatus:      &promotionStatus,
		CommissionBalance:    &agentData.CommissionBalance,
		AssessmentDays:       proto.Int32(int32(assessmentDays)),
		TargetDays:           &assessmentTarget.AssessmentDays,
		CurrentInviteCount:   &agentLevelStats.InviteCount,
		TargetInviteCount:    &assessmentTarget.TargetInviteCount,
		CurrentHandCardCount: &agentLevelStats.HandCardCount,
		TargetHandCardCount:  &assessmentTarget.TargetHandCardCount,
		CurrentCommission:    &agentLevelStats.CommissionAmount,
		TargetCommission:     &assessmentTarget.TargetCommission,
	}, nil
}

func getAssessmentDays(agentPromotionRecord model.AgentPromotionChange, agentLevelConfigData model.AgentLevelConfigGlobal) int {
	assessmentDays := 0
	//如果是在考核中
	if agentPromotionRecord.ID != 0 && agentPromotionRecord.PromotionStatus == model.PromotionStatusAssessing {
		if agentLevelConfigData.PromotionCondition != nil {
			objectTime := agentPromotionRecord.AssessmentStartTime.AddDate(0, 0, int(agentLevelConfigData.PromotionCondition.AssessmentDays))
			nowTime := time.Now()
			//剩余天数 AssessmentDays
			assessmentDays = utils.DaysDiffCeil(nowTime, objectTime)
		}
	}
	return assessmentDays
}

//getPromotionStatus 获取晋升的状态
/**
agentPromotionRecordAssessing 正在晋升的级别信息
agentLevelConfigData 当前用户所处的等级信息
*/
func getPromotionStatus(agentLevelStats model.AgentLevelStats, agentPromotionRecordAssessing model.AgentPromotionChange, agentLevelConfigData, nextAgentLevelConfigData *model.AgentLevelConfigGlobal) (int32, model.AssessmentTarget, error) {
	assessmentTarget := model.AssessmentTarget{}
	//	检查是否为晋级考核中
	if agentPromotionRecordAssessing.PromotionStatus == model.PromotionStatusAssessing {
		//返回晋级考核的条件
		assessmentTarget = model.AssessmentTarget{
			AssessmentDays:      agentLevelConfigData.PromotionCondition.AssessmentDays,
			TargetInviteCount:   agentLevelConfigData.PromotionCondition.TargetInviteCount,
			TargetHandCardCount: agentLevelConfigData.PromotionCondition.TargetHandCardCount,
			TargetCommission:    agentLevelConfigData.PromotionCondition.TargetCommission,
		}
		return global.PromotionStatusAssessing, assessmentTarget, nil
	}
	//如果申请中，不可以再次申请
	if agentPromotionRecordAssessing.PromotionStatus == model.PromotionStatusApplying {
		//返回升级的条件
		assessmentTarget = model.AssessmentTarget{
			AssessmentDays:      0,
			TargetInviteCount:   agentLevelConfigData.UpgradeCondition.TargetInviteCount,
			TargetHandCardCount: agentLevelConfigData.UpgradeCondition.TargetHandCardCount,
			TargetCommission:    agentLevelConfigData.UpgradeCondition.TargetCommission,
		}
		return global.PromotionStatusNotAllowed, assessmentTarget, nil
	}
	//如果没有下一个等级了，不可晋升
	if nextAgentLevelConfigData == nil {
		//返回当前级别保级的条件
		assessmentTarget = model.AssessmentTarget{
			AssessmentDays:      agentLevelConfigData.RetainCondition.AssessmentDays,
			TargetInviteCount:   agentLevelConfigData.RetainCondition.TargetInviteCount,
			TargetHandCardCount: agentLevelConfigData.RetainCondition.TargetHandCardCount,
			TargetCommission:    agentLevelConfigData.RetainCondition.TargetCommission,
		}
		return global.PromotionStatusAssessing, assessmentTarget, nil
	}
	//	是否达到升级件，不为空则
	if nextAgentLevelConfigData.UpgradeCondition != nil {
		//返回升级到下一级所需条件
		assessmentTarget = model.AssessmentTarget{
			AssessmentDays:      0,
			TargetInviteCount:   nextAgentLevelConfigData.UpgradeCondition.TargetInviteCount,
			TargetHandCardCount: nextAgentLevelConfigData.UpgradeCondition.TargetHandCardCount,
			TargetCommission:    nextAgentLevelConfigData.UpgradeCondition.TargetCommission,
		}
		//-----------判断人数，不足则不可以晋升
		if agentLevelStats.InviteCount < nextAgentLevelConfigData.UpgradeCondition.TargetInviteCount {
			return global.PromotionStatusNotAllowed, assessmentTarget, nil
		}
		//-----------判断手牌数，不足则不可以晋升
		if agentLevelStats.HandCardCount < nextAgentLevelConfigData.UpgradeCondition.TargetHandCardCount {
			return global.PromotionStatusNotAllowed, assessmentTarget, nil
		}
		//-----------判断佣金数，不足则不可以晋升
		if agentLevelStats.CommissionAmount < nextAgentLevelConfigData.UpgradeCondition.TargetCommission {
			return global.PromotionStatusNotAllowed, assessmentTarget, nil
		}
	}
	//未设置升级条件，属于错误数据，不允许晋升
	if nextAgentLevelConfigData.UpgradeCondition == nil {
		global2.LOG.Error("nextAgentLevelConfigData.UpgradeCondition ：", "升级条件异常agentLevelConfigID：", agentLevelConfigData.ID)
		//数据错误了，返回0
		assessmentTarget = model.AssessmentTarget{}
		return global.PromotionStatusNotAllowed, assessmentTarget, nil
	}
	//可以晋升
	//返回升级到下一级所需条件
	assessmentTarget = model.AssessmentTarget{
		AssessmentDays:      0,
		TargetInviteCount:   nextAgentLevelConfigData.UpgradeCondition.TargetInviteCount,
		TargetHandCardCount: nextAgentLevelConfigData.UpgradeCondition.TargetHandCardCount,
		TargetCommission:    nextAgentLevelConfigData.UpgradeCondition.TargetCommission,
	}
	return global.PromotionStatusAllowed, assessmentTarget, nil
}

// AgentStats 代理统计列表
func AgentStats(args []interface{}) {
	message := args[0].(*msg.AgentStatsReq) // 收到的消息
	agent := args[1].(gate.Agent)           // 消息的发送者
	//参数校验
	if (message.CommissionDepth == nil || *message.CommissionDepth == 0) || (message.UserId == nil || *message.UserId == 0) {
		agent.WriteMsg(&msg.ErrorResponse{
			NErrorCode: proto.Int32(10013),
			SErrorText: proto.String("parameter error"),
		})
		return
	}
	pageSize := int32(10)
	if message.PageSize != nil && *message.PageSize != 0 {
		pageSize = *message.PageSize
	}
	page := int32(1)
	if message.Page != nil && *message.Page != 0 {
		page = *message.Page
	}
	//查询自己的信息
	agentData := model.Agent{}
	err := global2.DB.Model(&model.Agent{}).Where("user_id = ?", message.UserId).First(&agentData).Error
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			global2.LOG.Error(err.Error())
			agent.WriteMsg(&msg.ErrorResponse{
				NErrorCode: proto.Int32(10014),
				SErrorText: proto.String(err.Error()),
			})
			return
		}
	}
	//查询当前登录用户的层级
	accountsInfo := model.AccountsInfo{}
	err = global2.DB.Model(&model.AccountsInfo{}).Where("UserID = ?", message.UserId).First(&accountsInfo).Error
	if err != nil {
		global2.LOG.Error(err.Error())
		agent.WriteMsg(&msg.ErrorResponse{
			NErrorCode: proto.Int32(10015),
			SErrorText: proto.String(err.Error()),
		})
		return
	}
	//需要筛选的用户层级
	//==========如果是代理===================
	queryDepth := accountsInfo.CommissionDepth + int(*message.CommissionDepth)
	//=============如果不是代理====================
	if agentData.ID == 0 || agentData.Role != model.RoleAgent {
		queryDepth = accountsInfo.CommissionDepth + int(*message.CommissionDepth) - 1
	}
	//	找出当前用户的所有下级用户
	uids := []int64{}
	err = global2.DB.Model(&model.UserRelation{}).Where("ancestor_id = ? and depth != 0", message.UserId).Pluck("descendant_id", &uids).Error
	if err != nil {
		global2.LOG.Error(err.Error())
		agent.WriteMsg(&msg.ErrorResponse{
			NErrorCode: proto.Int32(10018),
			SErrorText: proto.String(err.Error()),
		})
		return
	}
	//如果没有邀请用户，直接返回
	if len(uids) == 0 {
		agent.WriteMsg(&msg.AgentStatsResp{
			List:            nil,
			Total:           proto.Int64(0),
			Page:            &page,
			PageSize:        &pageSize,
			TotalCommission: proto.String("0.00"),
			InviteCount:     proto.Int64(int64(len(uids))),
			CommissionRate:  proto.Int32(0),
		})
		return
	}
	//返佣由高到低
	sortOrderStr := "commission desc,invite_count desc,accounts_info.UserID asc"
	if message.SortOrder != nil && *message.SortOrder == 1 {
		//返佣由低到高
		sortOrderStr = "commission asc,invite_count desc,accounts_info.UserID asc"
	}
	//	找出这个层级下面的用户
	accountsInfoList := []*model.AgentStatsResp{}
	total := int64(0)
	db := queryAgentStats(*message.UserId, uids, queryDepth)
	err = db.Select("accounts_info.UserID,accounts_info.FaceID,accounts_info.NickName,accounts_info.TGUserNmae,COALESCE(agent.invite_count, 0) AS invite_count,COALESCE(user_relation.commission, 0) AS commission").
		Count(&total).Scopes(common_request.Paginate(message.Page, message.PageSize)).Order(sortOrderStr).Find(&accountsInfoList).Error
	if err != nil {
		global2.LOG.Error(err.Error())
		agent.WriteMsg(&msg.ErrorResponse{
			NErrorCode: proto.Int32(10019),
			SErrorText: proto.String(err.Error()),
		})
		return
	}
	//如果不是代理，返回的佣金为0
	if agentData.ID == 0 || agentData.Role != model.RoleAgent {
		agentStatsDataList := []*msg.AgentStatsData{}
		for _, v := range accountsInfoList {
			totalCommission := fmt.Sprintf("%.2f", v.Commission)
			agentStatsDataList = append(agentStatsDataList, &msg.AgentStatsData{
				UserId:          &v.UserID,
				AvatarUrl:       v.FaceID,
				RebateLevel:     message.CommissionDepth,
				NickName:        v.NickName,
				TgId:            v.TGUserName,
				TotalCommission: &totalCommission,
				InviteCount:     &v.InviteCount,
			})
		}
		agent.WriteMsg(&msg.AgentStatsResp{
			List:            agentStatsDataList,
			Total:           proto.Int64(total),
			Page:            &page,
			PageSize:        &pageSize,
			TotalCommission: proto.String("0.00"),
			InviteCount:     proto.Int64(int64(len(agentStatsDataList))), //人数
			CommissionRate:  proto.Int32(0),
		})
		return
	}
	//如果是代理
	agentStatsTotal := model.AgentStatsTotal{}
	err = queryAgentStats(*message.UserId, uids, queryDepth).Session(&gorm.Session{}).Select("sum(user_relation.commission) as totalCommission").First(&agentStatsTotal).Error
	if err != nil {
		global2.LOG.Error(err.Error())
		agent.WriteMsg(&msg.ErrorResponse{
			NErrorCode: proto.Int32(10020),
			SErrorText: proto.String(err.Error()),
		})
		return
	}
	agentStatsDataList := []*msg.AgentStatsData{}
	for _, v := range accountsInfoList {
		totalCommission := fmt.Sprintf("%.2f", v.Commission)
		agentStatsDataList = append(agentStatsDataList, &msg.AgentStatsData{
			UserId:          &v.UserID,
			AvatarUrl:       v.FaceID,
			RebateLevel:     message.CommissionDepth,
			NickName:        v.NickName,
			TgId:            v.TGUserName,
			TotalCommission: &totalCommission,
			InviteCount:     &v.InviteCount,
		})
	}
	//是否使用全局配置
	rebateConfigList := agentData.RebateConfig
	if agentData.RebateIsDefault == model.RebateDefaultYes {
		agentLevelConfigGlobalData := &model.AgentLevelConfigGlobal{}
		err = global2.DB.Model(&model.AgentLevelConfigGlobal{}).Where("id = ?", agentData.LevelID).First(&agentLevelConfigGlobalData).Error
		if err != nil {
			global2.LOG.Error(err.Error())
			agent.WriteMsg(&msg.ErrorResponse{
				NErrorCode: proto.Int32(10021),
				SErrorText: proto.String(err.Error()),
			})
			return
		}
		rebateConfigList = agentLevelConfigGlobalData.RebateConfig
	}
	rebateConfigMap := map[int32]*model.RebateConfigData{}
	for _, v := range rebateConfigList {
		rebateConfigMap[v.Level] = v
	}
	if _, ok := rebateConfigMap[*message.CommissionDepth]; !ok {
		global2.LOG.Error("Commission level error！message.CommissionDepth：", *message.CommissionDepth)
		agent.WriteMsg(&msg.ErrorResponse{
			NErrorCode: proto.Int32(10022),
			SErrorText: proto.String("Commission level error！"),
		})
		return
	}
	rebateConfig := rebateConfigMap[*message.CommissionDepth]

	//查询这个代理的配置信息
	totalCommission := fmt.Sprintf("%.2f", agentStatsTotal.TotalCommission)
	agent.WriteMsg(&msg.AgentStatsResp{
		List:            agentStatsDataList,
		Total:           proto.Int64(total),
		Page:            &page,
		PageSize:        &pageSize,
		TotalCommission: proto.String(totalCommission), //佣金
		InviteCount:     proto.Int64(total),
		CommissionRate:  proto.Int32(rebateConfig.CommissionRate), //佣金比例
	})
	return
	//TODO 俱乐部逻辑，后期版本补充
}

func queryAgentStats(userId int64, uids []int64, queryDepth int) *gorm.DB {
	return global2.DB.Model(&model.AccountsInfo{}).Joins("left join agent on accounts_info.UserID = agent.user_id").
		Joins("left join user_relation on accounts_info.UserID = user_relation.descendant_id").
		Where("UserID in ?", uids).Where("accounts_info.commission_depth = ?", queryDepth). //层级筛选
		Where("user_relation.ancestor_id = ?", userId)                                      //当期用户
}
