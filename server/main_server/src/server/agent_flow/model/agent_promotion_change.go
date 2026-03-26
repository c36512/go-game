package model

import (
	"time"
)

// 晋升类型
const (
	PromotionTypeAuto   int8 = 1 // 系统自动
	PromotionTypeManual int8 = 2 // 人工操作
)

// 晋升状态
const (
	PromotionStatusApplying  int8 = 1 // 申请中
	PromotionStatusAssessing int8 = 2 // 考核中
	PromotionStatusApproved  int8 = 3 // 已通过
	PromotionStatusRejected  int8 = 4 // 已拒绝
	PromotionStatusFailed    int8 = 5 // 考核失败
)

// AgentPromotionChange 代理晋升及等级变化记录表
type AgentPromotionChange struct {
	ID                  int64      `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	UserID              int64      `gorm:"column:user_id;not null;index" json:"user_id"`
	OldType             int8       `gorm:"column:old_type;not null" json:"old_type"`
	OldLevel            int32      `gorm:"column:old_level;not null" json:"old_level"`
	NewType             *int8      `gorm:"column:new_type" json:"new_type"`   // 可为 NULL
	NewLevel            *int32     `gorm:"column:new_level" json:"new_level"` // 可为 NULL
	PromotionType       int8       `gorm:"column:promotion_type;not null;default:1" json:"promotion_type"`
	PromotionStatus     int8       `gorm:"column:promotion_status;not null;default:1" json:"promotion_status"` //晋升状态：1=申请中，2=考核中，3=已通过，4=已拒绝，5=考核失败
	AssessmentStartTime *time.Time `gorm:"column:assessment_start_time" json:"assessment_start_time"`          // 可为 NULL
	Reason              string     `gorm:"column:reason;type:varchar(255)" json:"reason"`
	OperatorID          int64      `gorm:"column:operator_id;not null;default:0" json:"operator_id"`
	CreatedAt           time.Time  `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt           time.Time  `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

// TableName 指定表名
func (AgentPromotionChange) TableName() string {
	return "agent_promotion_change"
}
