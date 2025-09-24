package models

import "time"
type CouponResp struct {
	Id                 uint   `json:"id"`
	Name               string `json:"name"`
	IsAvailable        bool   `json:"available"`
	DiscountPercentage int    `json:"discount_percentage"`
	MinimumPrice        float64 `json:"minimum_price" gorm:"default:500"`
}



// CouponUsage model
type CouponUsage struct {
	ID        uint      `json:"id" gorm:"primaryKey;column:id"`
	UserID    uint      `json:"user_id" gorm:"column:user_id"`
	CouponID  uint      `json:"coupon_id" gorm:"column:coupon_id"`
	UsedAt    time.Time `json:"used_at" gorm:"column:used_at"`
	CreatedAt time.Time `json:"created_at" gorm:"column:created_at"`
}

// TableName specifies the custom table name for CouponUsage
func (CouponUsage) TableName() string {
	return "coupon_usages"
}
// Coupon model - matches your actual discount_coupon table structure
type Coupon struct {
	Id                 uint    `json:"id" gorm:"primaryKey;column:id"`
	Name               string  `json:"name" gorm:"unique;column:name"`
	IsAvailable        bool    `json:"is_available" gorm:"default:false;column:is_available"`
	DiscountPercentage int     `json:"discount_percentage" gorm:"default:5;column:discount_percentage"`
	MinimumPrice       float64 `json:"minimum_price" gorm:"default:500;column:minimum_price"`
	// Removed the time fields since they don't exist in the database
}

// TableName specifies the custom table name for Coupon
func (Coupon) TableName() string {
	return "discount_coupon"
}