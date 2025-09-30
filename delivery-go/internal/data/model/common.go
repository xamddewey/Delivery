package model

import (
	"time"
)

// AddressBook 地址簿
type AddressBook struct {
	ID           int64  `gorm:"primaryKey;column:id" json:"id"`
	UserID       int64  `gorm:"column:user_id" json:"user_id"`
	Consignee    string `gorm:"column:consignee" json:"consignee"`
	Sex          string `gorm:"column:sex" json:"sex"`
	Phone        string `gorm:"column:phone" json:"phone"`
	ProvinceCode string `gorm:"column:province_code" json:"province_code"`
	ProvinceName string `gorm:"column:province_name" json:"province_name"`
	CityCode     string `gorm:"column:city_code" json:"city_code"`
	CityName     string `gorm:"column:city_name" json:"city_name"`
	DistrictCode string `gorm:"column:district_code" json:"district_code"`
	DistrictName string `gorm:"column:district_name" json:"district_name"`
	Detail       string `gorm:"column:detail" json:"detail"`
	Label        string `gorm:"column:label" json:"label"`
	IsDefault    int    `gorm:"column:is_default;default:0" json:"is_default"`
}

// TableName 指定表名
func (AddressBook) TableName() string {
	return "address_book"
}

// ShoppingCart 购物车
type ShoppingCart struct {
	ID         int64     `gorm:"primaryKey;column:id" json:"id"`
	Name       string    `gorm:"column:name" json:"name"`
	Image      string    `gorm:"column:image" json:"image"`
	UserID     int64     `gorm:"column:user_id" json:"user_id"`
	DishID     int64     `gorm:"column:dish_id" json:"dish_id"`
	SetmealID  int64     `gorm:"column:setmeal_id" json:"setmeal_id"`
	DishFlavor string    `gorm:"column:dish_flavor" json:"dish_flavor"`
	Number     int       `gorm:"column:number;default:1" json:"number"`
	Amount     float64   `gorm:"column:amount" json:"amount"`
	CreateTime time.Time `gorm:"column:create_time;autoCreateTime" json:"create_time"`
}

// TableName 指定表名
func (ShoppingCart) TableName() string {
	return "shopping_cart"
}
