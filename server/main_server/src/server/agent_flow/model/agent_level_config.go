package model

import (
	"database/sql/driver"
	"encoding/json"
	"errors"

	"time"

	"gorm.io/gorm"
)

const (
	RebateMethodTotalEarnings   = 1 // 收益总额返佣
	RebateMethodBalanceEarnings = 2 // 收益余额返佣
)

type AgentLevelConfigGlobal struct {
	ID                 int64             `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Type               int32             `gorm:"column:type;not null;default:1;comment:1=初级代理 2=高级代理" json:"type"`
	Level              int32             `gorm:"column:level;not null;default:0;comment:等级值" json:"level"`
	LevelName          string            `gorm:"column:level_name;type:varchar(255);not null;default:'';comment:代理等级名称" json:"level_name"`
	UpgradeCondition   *UpgradeTarget    `gorm:"column:upgrade_condition;type:json;comment:升级条件" json:"upgrade_condition"`
	RetainCondition    *AssessmentTarget `gorm:"column:retain_condition;type:json;comment:保级考核条件" json:"retain_condition"`
	PromotionCondition *AssessmentTarget `gorm:"column:promotion_condition;type:json;comment:晋升考核条件" json:"promotion_condition"`
	CommissionConfig   *json.RawMessage  `gorm:"column:commission_config;type:json;comment:提佣配置" json:"commission_config"`
	RebateConfig       RebateConfigList  `gorm:"column:rebate_config;type:json;comment:返佣配置" json:"rebate_config"`
	CreatedAt          *time.Time        `gorm:"column:created_at;comment:创建时间" json:"created_at"`
	UpdatedAt          *time.Time        `gorm:"column:updated_at;comment:更新时间" json:"updated_at"`
	DeletedAt          gorm.DeletedAt    `gorm:"column:deleted_at;index;comment:删除时间（逻辑删除）" json:"deleted_at"`
}

// AssessmentTarget 考核结构体
type AssessmentTarget struct {
	AssessmentDays      int32   `json:"assessmentDays"`      //考核周期，天数
	TargetInviteCount   int32   `json:"targetInviteCount"`   //目标邀请人数
	TargetHandCardCount int32   `json:"targetHandCardCount"` //目标手牌数
	TargetCommission    float32 `json:"targetCommission"`    //目标佣金
}

// UpgradeTarget 升级用的结构体
type UpgradeTarget struct {
	TargetInviteCount   int32   `json:"targetInviteCount"`
	TargetHandCardCount int32   `json:"targetHandCardCount"`
	TargetCommission    float32 `json:"targetCommission"`
}

// Value 存储
func (a *AssessmentTarget) Value() (driver.Value, error) {
	return json.Marshal(a)
}

// Scan 读取
func (a *AssessmentTarget) Scan(value interface{}) error {
	if value == nil {
		*a = AssessmentTarget{}
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("failed to unmarshal AssessmentTarget")
	}

	return json.Unmarshal(bytes, a)
}
func (a *UpgradeTarget) Value() (driver.Value, error) {
	return json.Marshal(a)
}

// Scan 读取
func (a *UpgradeTarget) Scan(value interface{}) error {
	if value == nil {
		*a = UpgradeTarget{}
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("failed to unmarshal UpgradeTarget")
	}

	return json.Unmarshal(bytes, a)
}

// TableName 指定表名
func (AgentLevelConfigGlobal) TableName() string {
	return "agent_level_config_global"
}

func (a *AgentLevelConfigGlobal) GetMaxLevelForType(db *gorm.DB, agentType int32) (int32, error) {
	var maxLevel int32
	err := db.Model(&AgentLevelConfigGlobal{}).
		Where("type = ?", agentType).
		Select("MAX(level)").
		Scan(&maxLevel).Error
	return maxLevel, err
}
func (a *AgentLevelConfigGlobal) GetMaxType(db *gorm.DB) (int32, error) {
	var maxType int32
	err := db.Model(&AgentLevelConfigGlobal{}).
		Select("MAX(type)").
		Scan(&maxType).Error
	return maxType, err
}

func (a *AgentLevelConfigGlobal) CanPromote(db *gorm.DB) (bool, error) {
	//当前等级内是否可以晋升
	maxLevel, err := a.GetMaxLevelForType(db, a.Type)
	if err != nil {
		return false, err
	}

	if a.Level < maxLevel {
		// Level 还没到最大，不可以晋级
		return true, nil
	}
	//下面是否还有可以晋升的等级
	maxType, err := a.GetMaxType(db)
	if err != nil {
		return false, err
	}

	if a.Type < maxType {
		// Type 可以晋级
		return true, nil
	}

	// Level 最大，Type 也最大，不能晋级
	return false, nil
}

// NextAgentLevelConfig 获取下一级配置信息
func (a *AgentLevelConfigGlobal) NextAgentLevelConfig(db *gorm.DB) (*AgentLevelConfigGlobal, error) {
	list := []*AgentLevelConfigGlobal{}
	err := db.Model(&AgentLevelConfigGlobal{}).Order("type desc,level desc").Find(&list).Error
	if err != nil {
		return nil, err
	}
	for k, v := range list {
		if v.ID == a.ID {
			nextKey := k - 1
			if nextKey >= 0 {
				return list[nextKey], nil
			}
			return nil, nil
		}
	}
	return nil, errors.New("代理数据不存在，获取晋级信息失败")
}
