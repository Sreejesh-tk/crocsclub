package domain

type Wishlist struct {
	ID        uint `gorm:"primaryKey;autoIncrement"`
	UserID    uint `gorm:"not null"`
	ProductID uint `gorm:"not null"`
}

func (Wishlist) TableName() string {
	return "wish_list"
}

// type WishlistItems struct {
// 	ID          uint     `json:"id" gorm:"primaryKey"`
// 	WishlistID  uint     `json:"wishlist_id" gorm:"not null"`
// 	Wishlist    Wishlist `json:"-" gorm:"foreignKey:WishlistID"`
// 	InventoryID uint     `json:"inventory_id" gorm:"not null"`
// 	IsWishlist  bool     `json:"is_wishlist" gorm:"default:false"`
// }
