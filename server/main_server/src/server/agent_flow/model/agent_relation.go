package model

import (
	"time"

	"gorm.io/gorm"
)

type AgentRelation struct {
	ID           int `gorm:"column:id;primaryKey;autoIncrement;comment:主键ID"`
	AncestorID   int `gorm:"column:ancestor_id;not null;default:0;comment:祖先代理ID"`
	DescendantID int `gorm:"column:descendant_id;not null;comment:后代代理ID"`
	Depth        int `gorm:"column:depth;not null;default:0;comment:层级深度（0=自己，1=直系下级代理，2=二级下级代理）"`

	CreatedAt *time.Time     `gorm:"column:created_at;autoCreateTime;comment:创建时间"`
	UpdatedAt *time.Time     `gorm:"column:updated_at;autoUpdateTime;comment:更新时间"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index;comment:删除时间（软删除）"`
}
