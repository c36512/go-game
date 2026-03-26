package model

import (
	"time"
)

// User 对应数据库user表
type User struct {
	ID            int32      `gorm:"column:Id;primaryKey;autoIncrement:true" json:"id"`
	LoginName     string     `gorm:"column:LoginName;size:50;default:''" json:"loginName"`
	LoginPwd      string     `gorm:"column:LoginPwd;size:50;default:''" json:"loginPwd"`
	FullName      string     `gorm:"column:FullName;size:50;default:''" json:"fullName"`
	Email         string     `gorm:"column:Email;size:100;default:''" json:"email"`
	Phone         string     `gorm:"column:Phone;size:20;default:''" json:"phone"`
	Enabled       int32      `gorm:"column:Enabled;not null;default:0" json:"enabled"` // 建议使用bool，此处按原表定义为int32
	PwdErrorCount int32      `gorm:"column:PwdErrorCount;not null;default:0" json:"pwdErrorCount"`
	LoginCount    int32      `gorm:"column:LoginCount;not null;default:0" json:"loginCount"`
	RegisterTime  *time.Time `gorm:"column:RegisterTime" json:"registerTime"`
	LastLoginTime *time.Time `gorm:"column:LastLoginTime" json:"lastLoginTime"`
	CreateId      int32      `gorm:"column:CreateId;default:0" json:"createId"`
	CreateBy      string     `gorm:"column:CreateBy;size:50;default:''" json:"createBy"`
	CreateTime    *time.Time `gorm:"column:CreateTime" json:"createTime"`
	ModifyId      int32      `gorm:"column:ModifyId;default:0" json:"modifyId"`
	ModifyBy      string     `gorm:"column:ModifyBy;size:50;default:''" json:"modifyBy"`
	ModifyTime    *time.Time `gorm:"column:ModifyTime" json:"modifyTime"`
	IsDeleted     int32      `gorm:"column:IsDeleted;default:0" json:"isDeleted"` // 建议使用gorm.DeletedAt，此处按原表定义为int32
	Mark          string     `gorm:"column:Mark;size:2000;default:''" json:"mark"`
	SystemGroup   int32      `gorm:"column:SystemGroup;default:0;comment:0普通用户 1系统管理员 2普通管理员" json:"systemGroup"`
	WhiteList     string     `gorm:"column:WhiteList;size:1000;default:null;comment:IP白名单" json:"whiteList"`
	AnencyCode    string     `gorm:"column:AnencyCode;size:100;default:'';comment:所关联的账号推广码" json:"anencyCode"`
	TwoPassword   string     `gorm:"column:TwoPassword;size:60;default:null;comment:二次验证密码" json:"twoPassword"`
}

// TableName 指定表名，映射到数据库中的"user"表。
// 如果结构体名称不是表的单数形式，或者表名需要特殊指定，此方法很有用[5](@ref)。
func (User) TableName() string {
	return "user"
}
