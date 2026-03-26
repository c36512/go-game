package model

import (
	"time"
)

// AgentLevelStats 代理等级周期统计表（用户在每个等级阶段的累计数据）
type AgentLevelStats struct {
	ID               int64      `gorm:"column:id;primaryKey;autoIncrement;comment:主键ID" json:"id"`
	UserID           int64      `gorm:"column:user_id;not null;comment:用户ID" json:"user_id"`
	LevelID          int64      `gorm:"column:level_id;not null;default:0;comment:代理等级" json:"level_id"`
	InviteCount      int32      `gorm:"column:invite_count;not null;default:0;comment:该等级期间累计邀请人数" json:"invite_count"`
	HandCardCount    int32      `gorm:"column:hand_card_count;not null;default:0;comment:该等级期间累计手牌数量" json:"hand_card_count"`
	CommissionAmount float32    `gorm:"column:commission_amount;type:decimal(10,2);not null;default:0.00;comment:该等级期间累计佣金" json:"commission_amount"`
	StartTime        time.Time  `gorm:"column:start_time;not null;comment:该等级开始时间" json:"start_time"`
	EndTime          *time.Time `gorm:"column:end_time;comment:该等级结束时间（NULL表示当前生效）" json:"end_time"`
	CreatedAt        time.Time  `gorm:"column:created_at;autoCreateTime;comment:创建时间" json:"created_at"`
	UpdatedAt        time.Time  `gorm:"column:updated_at;autoUpdateTime;comment:更新时间" json:"updated_at"`
}

// TableName 指定表名
func (AgentLevelStats) TableName() string {
	return "agent_level_stats"
}
