package model

import (
	"time"
)

// Orders 订单实体
type Orders struct {
	ID                int64      `gorm:"primaryKey;column:id" json:"id"`
	Number            string     `gorm:"column:number" json:"number"`
	Status            int        `gorm:"column:status;default:1" json:"status"` // 订单状态 1-待付款 2-待接单 3-已接单 4-派送中 5-已完成 6-已取消
	UserID            int64      `gorm:"column:user_id" json:"user_id"`
	AddressBookID     int64      `gorm:"column:address_book_id" json:"address_book_id"`
	OrderTime         time.Time  `gorm:"column:order_time" json:"order_time"`
	CheckoutTime      *time.Time `gorm:"column:checkout_time" json:"checkout_time"`
	PayMethod         int        `gorm:"column:pay_method;default:1" json:"pay_method"` // 支付方式 1-微信 2-支付宝
	PayStatus         int        `gorm:"column:pay_status;default:0" json:"pay_status"` // 支付状态 0-未支付 1-已支付 2-退款
	Amount            float64    `gorm:"column:amount" json:"amount"`
	Remark            string     `gorm:"column:remark" json:"remark"`
	Phone             string     `gorm:"column:phone" json:"phone"`
	Address           string     `gorm:"column:address" json:"address"`
	UserName          string     `gorm:"column:user_name" json:"user_name"`
	Consignee         string     `gorm:"column:consignee" json:"consignee"`
	CancelReason      string     `gorm:"column:cancel_reason" json:"cancel_reason"`
	RejectionReason   string     `gorm:"column:rejection_reason" json:"rejection_reason"`
	CancelTime        *time.Time `gorm:"column:cancel_time" json:"cancel_time"`
	EstimatedDelivery *time.Time `gorm:"column:estimated_delivery_time" json:"estimated_delivery_time"`
	DeliveryStatus    int        `gorm:"column:delivery_status;default:1" json:"delivery_status"` // 配送状态 1-立即送出 0-选择具体时间
	DeliveryTime      *time.Time `gorm:"column:delivery_time" json:"delivery_time"`
	PackAmount        int        `gorm:"column:pack_amount" json:"pack_amount"`
	TablewareNumber   int        `gorm:"column:tableware_number" json:"tableware_number"`
	TablewareStatus   int        `gorm:"column:tableware_status;default:1" json:"tableware_status"` // 餐具数量状态 1-按餐量提供 0-选择具体数量
}

// TableName 指定表名
func (Orders) TableName() string {
	return "orders"
}

// OrderDetail 订单明细
type OrderDetail struct {
	ID         int64   `gorm:"primaryKey;column:id" json:"id"`
	Name       string  `gorm:"column:name" json:"name"`
	OrderID    int64   `gorm:"column:order_id" json:"order_id"`
	DishID     int64   `gorm:"column:dish_id" json:"dish_id"`
	SetmealID  int64   `gorm:"column:setmeal_id" json:"setmeal_id"`
	DishFlavor string  `gorm:"column:dish_flavor" json:"dish_flavor"`
	Number     int     `gorm:"column:number;default:1" json:"number"`
	Amount     float64 `gorm:"column:amount" json:"amount"`
	Image      string  `gorm:"column:image" json:"image"`
}

// TableName 指定表名
func (OrderDetail) TableName() string {
	return "order_detail"
}
