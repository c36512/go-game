package model

import (
	"time"

	"gorm.io/gorm"
)

type UserRelation struct {
	ID           int64          `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	AncestorID   int64          `gorm:"column:ancestor_id;not null;default:0;comment:祖先id" json:"ancestor_id"`
	DescendantID int64          `gorm:"column:descendant_id;not null;comment:后代代理ID" json:"descendant_id"`
	Depth        int            `gorm:"column:depth;not null;default:0;comment:层级深度" json:"depth"`
	CreatedAt    *time.Time     `gorm:"column:created_at;comment:创建时间" json:"created_at"`
	UpdatedAt    *time.Time     `gorm:"column:updated_at;comment:更新时间" json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"column:deleted_at;index;comment:删除时间" json:"-"`
	Commission   float64        `gorm:"column:commission;index;comment:代理佣金" json:"commission"`
}

// TableName 指定表名
func (UserRelation) TableName() string {
	return "user_relation"
}

// AddUserRelation 添加一个用户
func AddUserRelation(db *gorm.DB, newUserID, parentID int64) error {
	return db.Transaction(func(tx *gorm.DB) error {
		// 先插入：自己 -> 自己（depth = 0）
		self := UserRelation{
			AncestorID:   newUserID,
			DescendantID: newUserID,
			Depth:        0,
		}
		if err := tx.Create(&self).Error; err != nil {
			return err
		}

		// 如果是顶级用户（没有父级）
		if parentID == 0 {
			return nil
		}

		//查询父级的所有祖先关系
		var parentRelations []UserRelation
		if err := tx.
			Where("descendant_id = ?", parentID).
			Find(&parentRelations).Error; err != nil {
			return err
		}

		//继承父级的祖先关系
		relations := make([]UserRelation, 0, len(parentRelations))
		for _, r := range parentRelations {
			relations = append(relations, UserRelation{
				AncestorID:   r.AncestorID,
				DescendantID: newUserID,
				Depth:        r.Depth + 1,
			})
		}

		//批量插入
		if len(relations) > 0 {
			if err := tx.Create(&relations).Error; err != nil {
				return err
			}
		}

		return nil
	})
}
