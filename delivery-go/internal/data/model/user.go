package model

import (
	"time"
)

// User 用户实体
type User struct {
	ID         int64     `gorm:"primaryKey;column:id" json:"id"`
	Openid     string    `gorm:"column:openid" json:"openid"`
	Name       string    `gorm:"column:name" json:"name"`
	Phone      string    `gorm:"column:phone" json:"phone"`
	Sex        string    `gorm:"column:sex" json:"sex"`
	IDNumber   string    `gorm:"column:id_number" json:"id_number"`
	Avatar     string    `gorm:"column:avatar" json:"avatar"`
	CreateTime time.Time `gorm:"column:create_time;autoCreateTime" json:"create_time"`
}

// TableName 指定表名
func (User) TableName() string {
	return "user"
}
