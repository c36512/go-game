package server

import (
	"errors"
	"fmt"
	"server/agent_flow/agent_scheduler/global"
	"server/agent_flow/model"
	"server/agent_flow/model/record_db"
	"sort"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// CalculateCommission 代理分佣
func CalculateCommission() {
	fmt.Println("xxxxxxxxxxxx", time.Now())
	taskNameX := "PaiJuWinLoseRecord"
	taskName := "agent_commission_sharing"
	scanCheckpoint := record_db.ScanCheckpoint{}
	err := global.MustGetGlobalDBByDBName("record").Model(&record_db.ScanCheckpoint{}).Where("source_table = ?", taskNameX).First(&scanCheckpoint).Error
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			global.LOG.Error(err.Error())
			return
		}
	}
	var total int64
	db := global.MustGetGlobalDBByDBName("record").Model(&record_db.PaiJuWinLoseRecord{}).
		Where("id > ?", scanCheckpoint.LastID)
	err = db.Count(&total).Error
	if err != nil {
		global.LOG.Error(err.Error())
		return
	}
	limit := int64(1000) //每次取100条
	//总页码
	totalPages := (total + limit - 1) / limit // 向上取整
	lastId := int64(0)
	for page := int64(1); page <= totalPages; page++ {
		paiJuWinLoseRecord := []*record_db.PaiJuWinLoseRecord{}
		err := global.MustGetGlobalDBByDBName("record").Model(&record_db.PaiJuWinLoseRecord{}).Where("id > ?", scanCheckpoint.LastID).Offset(int((page - 1) * limit)).Limit(int(limit)).Find(&paiJuWinLoseRecord).Error
		if err != nil {
			global.LOG.Error(err.Error())
			return
		}
		//处理分佣逻辑
		//更新游标值
		lastId = paiJuWinLoseRecord[len(paiJuWinLoseRecord)-1].ID
		global.LOG.Release("paiJuWinLoseRecord==============================%v", lastId)
	}
	global.LOG.Release("执行完成")
	//	更新最后的id
	if scanCheckpoint.ID == 0 {
		err = global.MustGetGlobalDBByDBName("record").Model(&record_db.ScanCheckpoint{}).Create(&record_db.ScanCheckpoint{
			TaskName:    taskName,
			SourceTable: taskNameX,
			LastID:      lastId,
			UpdatedAt:   time.Now(),
		}).Error
		if err != nil {
			global.LOG.Error(err.Error())
			return
		}
		return
	}
	err = global.MustGetGlobalDBByDBName("record").Model(&record_db.ScanCheckpoint{}).Where("id = ?", scanCheckpoint.ID).Updates(map[string]interface{}{
		"last_id":    lastId,
		"updated_at": time.Now(),
	}).Error
	if err != nil {
		global.LOG.Error(err.Error())
		return
	}
}

// AgentCommissionSharing 处理分佣逻辑
func AgentCommissionSharing(userID int64, drawWater float64, handCardCount int32) {
	//找出这个用户的分佣层级信息
	accountsInfo := model.AccountsInfo{}
	err := global.DB.Model(&model.AccountsInfo{}).Where("UserID = ?", userID).Find(&accountsInfo).Error
	if err != nil {
		global.LOG.Error("model.AccountsInfo NotFound", err.Error())
		return
	}
	//如果分佣层级为0，这个用户为顶级(自然用户)，无需分佣
	if accountsInfo.CommissionDepth == 0 {
		return
	}
	//如果不是顶级，计算出上级的级别
	superiorCommissionDepth := accountsInfo.CommissionDepth - 1
	//找出这个代理
	agentData := model.Agent{}
	err = global.DB.Model(&model.UserRelation{}).Where("user_relation.descendant_id = ?", userID).
		Joins("LEFT JOIN agent ON agent.user_id = user_relation.descendant_id").
		Joins("LEFT JOIN accounts_info ON accounts_info.UserID = user_relation.descendant_id").
		Where("role = ?", model.RoleAgent).Where("accounts_info.commission_depth = ?", superiorCommissionDepth).
		Select("agent.*").First(&agentData).Error
	if err != nil {
		global.LOG.Error(err.Error())
		return
	}
	//	如果是独有的就取独有分佣信息，否则取当前用户代理层级的全局分佣信息
	rebateConfigList := agentData.RebateConfig
	//使用默认的分佣信息
	if agentData.RebateIsDefault == model.RebateDefaultYes {
		agentLevelConfigGlobal := model.AgentLevelConfigGlobal{}
		err = global.DB.Model(&model.AgentLevelConfigGlobal{}).Where("id = ?", agentData.LevelID).First(&agentLevelConfigGlobal).Error
		if err != nil {
			global.LOG.Error(err.Error())
			return
		}
		rebateConfigList = agentLevelConfigGlobal.RebateConfig
	}
	//由小到大进行排序
	sort.Slice(rebateConfigList, func(i, j int) bool {
		return rebateConfigList[i].Level < rebateConfigList[j].Level
	})
	//代理列表，级别由小到大
	agentRebateConfigDataList := []model.AgentRebateConfigData{}
	//查询整个链路的代理
	for _, data := range rebateConfigList {
		//找出这个代理
		rebateAgentData := model.Agent{}
		err = global.DB.Model(&model.UserRelation{}).Where("user_relation.descendant_id = ?", userID).
			Joins("LEFT JOIN agent ON agent.user_id = user_relation.descendant_id").
			Joins("LEFT JOIN accounts_info ON accounts_info.UserID = user_relation.descendant_id").
			Where("role = ?", model.RoleAgent).Where("accounts_info.commission_depth = ?", superiorCommissionDepth).
			Select("agent.*,accounts_info.commission_depth").First(&rebateAgentData).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				break
			}
			//	如果出错，记录出错信息
			global.LOG.Error(err.Error())
			continue
		}
		agentRebateConfigDataList = append(agentRebateConfigDataList, model.AgentRebateConfigData{
			Agent:          rebateAgentData,     //代理信息
			CommissionRate: data.CommissionRate, //分佣比例
			RelativeLevel:  data.Level,
		})
	}
	//	开始分佣
	err = global.DB.Transaction(func(tx *gorm.DB) error {
		for _, agentRebateConfigData := range agentRebateConfigDataList {
			rate := decimal.NewFromInt(int64(agentRebateConfigData.CommissionRate))
			draw := decimal.NewFromFloat(drawWater)
			commission, ok := draw.Mul(rate).Div(decimal.NewFromInt(10000)).Float64()
			if ok {
				global.LOG.Error("draw.Mul(rate).Div(decimal.NewFromInt(10000)).Float64() ERR:", userID)
			}
			//	agent账户加佣金
			err = tx.Model(&model.Agent{}).Where("id = ?", agentRebateConfigData.Agent.ID).Updates(map[string]interface{}{
				"commission_balance": gorm.Expr("commission_balance + ?", commission),
				"total_commission":   gorm.Expr("total_commission + ?", commission),
			}).Error
			if err != nil {
				global.LOG.Error(err.Error())
				return err
			}
			//关系关联表记录佣金贡献
			err = tx.Model(&model.UserRelation{}).Where("ancestor_id = ? and descendant_id = ?", agentRebateConfigData.Agent.UserID, userID).Updates(map[string]interface{}{
				"commission": gorm.Expr("commission + ?", commission),
			}).Error
			if err != nil {
				global.LOG.Error(err.Error())
				return err
			}
			//	分佣记录表
			err = tx.Model(&model.AgentCommissionFlow{}).Create(&model.AgentCommissionFlow{
				SourceUserID:     userID,
				TargetAgentID:    agentRebateConfigData.Agent.UserID,
				RelativeLevel:    agentRebateConfigData.RelativeLevel,
				CommissionRate:   agentRebateConfigData.CommissionRate,
				CommissionAmount: commission,
				OriginAmount:     drawWater,
				CreatedAt:        time.Now(),
			}).Error
			if err != nil {
				global.LOG.Error(err.Error())
				return err
			}
			//	阶段分佣统计表
			//查询最后一条等级周期是不是当前等级，如果是则更新，不是则新建
			//注意~！！！！！！不可查询该用户这个周期是否存在，因为存在升降级，相同等级可能有很多条
			agentLevelStatsData := model.AgentLevelStats{}
			err = global.DB.Model(&model.AgentLevelStats{}).Where("user_id = ?", agentRebateConfigData.Agent.UserID).
				Order("id desc").First(&agentLevelStatsData).Error
			if err != nil {
				if !errors.Is(err, gorm.ErrRecordNotFound) {
					global.LOG.Error(err.Error())
					return err
				}
			}
			//如果是则更新
			if agentLevelStatsData.LevelID == agentRebateConfigData.Agent.LevelID {
				err = global.DB.Model(&model.AgentLevelStats{}).Where("id = ?", agentLevelStatsData.ID).Updates(map[string]interface{}{
					"commission_amount": gorm.Expr("commission_amount + ?", commission),
					"hand_card_count":   gorm.Expr("hand_card_count + ?", handCardCount),
				}).Error
				if err != nil {
					global.LOG.Error(err.Error())
					return err
				}
			} else {
				//	否则，新建一条记录
				err = global.DB.Model(&model.AgentLevelStats{}).Create(&model.AgentLevelStats{
					UserID:           agentRebateConfigData.Agent.UserID,
					LevelID:          agentRebateConfigData.Agent.LevelID,
					CommissionAmount: float32(commission),
					HandCardCount:    handCardCount,
					StartTime:        time.Now(),
				}).Error
				if err != nil {
					global.LOG.Error(err.Error())
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		global.LOG.Error(err.Error())
	}
}
