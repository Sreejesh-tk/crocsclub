package domain

import "time"


type Coupon struct{
	Id                 uint   `json:"id" gorm:"primarykey"`
	Name               string `json:"name" gorm:"unique"`
	IsAvailable        bool   `json:"is_available" gorm:"default:false"`
	DiscountPercentage int    `json:"discount_percentage" gorm:"default:5"`
	MinimumPrice        float64 `json:"minimum_price" gorm:"default:500"`


	ValidFrom           time.Time `json:"valid_from"`    // Add this
	ValidUntil          time.Time `json:"valid_until"`   // Add this
	CreatedAt           time.Time `json:"created_at"`
}