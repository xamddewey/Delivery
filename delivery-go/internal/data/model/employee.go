package model

import (
	"time"
)

// Employee 员工实体
type Employee struct {
	ID         int64     `gorm:"primaryKey;column:id" json:"id"`
	Name       string    `gorm:"column:name" json:"name"`
	Username   string    `gorm:"column:username" json:"username"`
	Password   string    `gorm:"column:password" json:"password"`
	Phone      string    `gorm:"column:phone" json:"phone"`
	Sex        string    `gorm:"column:sex" json:"sex"`
	IDNumber   string    `gorm:"column:id_number" json:"id_number"`
	Status     int       `gorm:"column:status;default:1" json:"status"`
	CreateTime time.Time `gorm:"column:create_time;autoCreateTime" json:"create_time"`
	UpdateTime time.Time `gorm:"column:update_time;autoUpdateTime" json:"update_time"`
	CreateUser int64     `gorm:"column:create_user" json:"create_user"`
	UpdateUser int64     `gorm:"column:update_user" json:"update_user"`
}

// TableName 指定表名
func (Employee) TableName() string {
	return "employee"
}
