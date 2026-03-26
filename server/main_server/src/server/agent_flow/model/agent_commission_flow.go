package model

import "time"

type AgentCommissionFlow struct {
	ID               int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	SourceUserID     int64     `gorm:"column:source_user_id;not null" json:"source_user_id"`                          // 产生收益的用户
	TargetAgentID    int64     `gorm:"column:target_agent_id;not null" json:"target_agent_id"`                        // 获得佣金的代理
	RelativeLevel    int32     `gorm:"column:relative_level;not null" json:"relative_level"`                          // 代理相对层级
	CommissionRate   int32     `gorm:"column:commission_rate;type:decimal(5,2);not null" json:"commission_rate"`      // 分佣比例
	CommissionAmount float64   `gorm:"column:commission_amount;type:decimal(20,2);not null" json:"commission_amount"` // 实际佣金
	OriginAmount     float64   `gorm:"column:origin_amount;type:decimal(20,2);not null" json:"origin_amount"`         // 原始收益金额
	CreatedAt        time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`                            // 创建时间
}

// TableName 设置表名
func (AgentCommissionFlow) TableName() string {
	return "agent_commission_flow"
}
