package model

import (
	"time"
)

// Category 分类实体
type Category struct {
	ID         int64     `gorm:"primaryKey;column:id" json:"id"`
	Type       int       `gorm:"column:type" json:"type"` // 类型 1-菜品分类 2-套餐分类
	Name       string    `gorm:"column:name" json:"name"`
	Sort       int       `gorm:"column:sort;default:0" json:"sort"`
	Status     int       `gorm:"column:status;default:0" json:"status"` // 状态 0-禁用 1-启用
	CreateTime time.Time `gorm:"column:create_time;autoCreateTime" json:"create_time"`
	UpdateTime time.Time `gorm:"column:update_time;autoUpdateTime" json:"update_time"`
	CreateUser int64     `gorm:"column:create_user" json:"create_user"`
	UpdateUser int64     `gorm:"column:update_user" json:"update_user"`
}

// TableName 指定表名
func (Category) TableName() string {
	return "category"
}
