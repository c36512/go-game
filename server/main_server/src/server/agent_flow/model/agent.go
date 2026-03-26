package model

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"

	"gorm.io/gorm"
)

const (
	RoleMember = 1 // 普通会员
	RoleAgent  = 2 // 代理
	RoleClub   = 3 // 俱乐部
)
const (
	RebateDefaultNo  = 0 // 不使用默认返佣配置信息
	RebateDefaultYes = 1 // 使用默认返佣配置信息
)

type Agent struct {
	ID                int64            `gorm:"column:id;primaryKey" json:"id"`
	UserID            int64            `gorm:"column:user_id;not null;default:0;comment:用户id" json:"user_id"`
	LevelID           int64            `gorm:"column:level_id;not null;default:0;comment:代理等级" json:"level_id"`
	Role              int32            `gorm:"column:role;not null;default:1" json:"role"`
	CommissionBalance float32          `gorm:"column:commission_balance;type:decimal(10,2);not null;default:0.00;comment:佣金余额" json:"commission_balance"`
	TotalCommission   float64          `gorm:"column:total_commission;type:decimal(10,2);not null;default:0.00;comment:总共获得的佣金总金额" json:"total_commission"`
	InviteCount       int64            `gorm:"column:invite_count;not null;default:0;comment:邀请人数" json:"invite_count"`
	HandCount         int64            `gorm:"column:hand_count;not null;default:0;comment:手牌数" json:"hand_count"`
	RebateConfig      RebateConfigList `gorm:"column:rebate_config;comment:返佣配置（JSON）" json:"rebate_config"`
	RebateMethod      int32            `gorm:"column:rebate_method;not null;default:0;comment:返佣方式，1：收益总额返佣，2：收益余额返佣" json:"rebate_method"`
	RebateIsDefault   int32            `gorm:"column:rebate_is_default;not null;default:1;comment:是否使用默认返佣，0：不使用，1：使用" json:"rebate_is_default"`
	CreatedAt         *time.Time       `gorm:"column:created_at;comment:创建时间" json:"created_at"`
	UpdatedAt         *time.Time       `gorm:"column:updated_at;comment:更新时间" json:"updated_at"`
	DeletedAt         gorm.DeletedAt   `gorm:"column:deleted_at;index;comment:删除时间" json:"-"`
}

// TableName 指定表名
func (Agent) TableName() string {
	return "agent"
}

type RebateConfigData struct {
	Level          int32 `json:"level"`          //提佣层级
	CommissionRate int32 `json:"commissionRate"` //提佣比例,这个是万分比，5000代表百分之50
}

type RebateConfigList []*RebateConfigData

// Scan 读取
func (r *RebateConfigList) Scan(value interface{}) error {
	if value == nil {
		*r = []*RebateConfigData{}
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("failed to unmarshal RebateConfigList")
	}

	return json.Unmarshal(bytes, r)
}

// Value 写入
func (r RebateConfigList) Value() (driver.Value, error) {
	return json.Marshal(r)
}

type AgentRebateConfigData struct {
	Agent          Agent
	CommissionRate int32 `json:"commissionRate"` //提佣比例,这个是万分比，5000代表百分之50
	RelativeLevel  int32 `json:"relativeLevel"`
}
