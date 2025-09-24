package models

type Wishlist struct {
	ID        uint        `json:"-" gorm:"primaryKey;not null"`
	UserID    uint        `json:"user_id" gorm:"not null"`
	User      UserDetails `json:"-"`
	ProductID uint        `json:"product_id" gorm:"not null"`
	Product   Inventories `json:"-"`
}
