package domain

import "time"

type Cart struct {
	ID     uint  `json:"id" gorm:"primarykey"`
	UserID uint  `json:"user_id" gorm:"not null"`
	Users  Users `json:"-" gorm:"foreignkey:UserID"`


	
	ProductID         uint    `json:"product_id"`
	Quantity          int     `json:"quantity"`
	CouponID          *uint   `json:"coupon_id"`
	DiscountPercentage float64 `json:"discount_percentage"`
}

type LineItems struct {
	ID          uint        `json:"id" gorm:"primarykey"`
	CartID      uint        `json:"cart_id" gorm:"not null"`
	Cart        Cart        `json:"-" gorm:"foreignkey:CartID"`
	InventoryID uint        `json:"inventory_id" gorm:"not null"`
	Inventories Inventories `json:"-" gorm:"foreignkey:InventoryID;constraint:OnDelete:CASCADE"`
	Quantity    int         `json:"quantity" gorm:"default:1"`
}





type CouponUsage struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	UserID    uint      `json:"user_id" gorm:"column:user_id"`
	CouponID  uint      `json:"coupon_id" gorm:"column:coupon_id"`
	UsedAt    time.Time `json:"used_at" gorm:"column:used_at"`
	CreatedAt time.Time `json:"created_at" gorm:"column:created_at"`
}

// TableName specifies the custom table name
func (CouponUsage) TableName() string {
	return "coupon_usages" // or whatever your table name is
}