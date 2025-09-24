package interfaces

import (
	"CrocsClub/pkg/utils/models"
)

type CartRepository interface {
	GetCart(id int) ([]models.GetCart, error)
	GetAddresses(id int) ([]models.Address, error)
	GetCartId(user_id int) (int, error)
	CreateNewCart(user_id int) (int, error)
	AddLineItems(cart_id, inventory_id, qty int) error
	CheckIfItemIsAlreadyAdded(cart_id, inventory_id int) (bool, error)
	CheckCart(userID int) (bool, error)


	GetTotalPrice(userID uint) (float64, error)
	ApplyCouponToCart(userID uint, couponID uint, discountPercentage float64) error
	IsCouponApplied(userID uint, couponID uint) (bool, error)
}
