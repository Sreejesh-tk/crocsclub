package repository

import (
	"CrocsClub/pkg/domain"
	"CrocsClub/pkg/repository/interfaces"
	"CrocsClub/pkg/utils/models"
	// "fmt"
	// "log"

	"gorm.io/gorm"
)

type cartRepository struct {
	DB *gorm.DB
}

func NewCartRepository(db *gorm.DB) interfaces.CartRepository {
	return &cartRepository{
		DB: db,
	}
}

func (ad *cartRepository) GetAddresses(id int) ([]models.Address, error) {

	var addresses []models.Address

	if err := ad.DB.Raw("SELECT * FROM address WHERE user_id=$1", id).Scan(&addresses).Error; err != nil {
		return []models.Address{}, err
	}

	return addresses, nil

}

func (ad *cartRepository) GetCart(id int) ([]models.GetCart, error) {

	var cart []models.GetCart

	if err := ad.DB.Raw("SELECT product.product_name,cart_products.quantity,line_items.total_price AS Total FROM line_items JOIN product ON cart_products.product_id=product.id WHERE user_id=$1", id).Scan(&cart).Error; err != nil {
		return []models.GetCart{}, err
	}

	return cart, nil

}

func (ad *cartRepository) GetCartId(user_id int) (int, error) {

	var id int

	if err := ad.DB.Raw("SELECT id FROM carts WHERE user_id=?", user_id).Scan(&id).Error; err != nil {
		return 0, err
	}

	return id, nil

}

func (i *cartRepository) CreateNewCart(userID int) (int, error) {
	var id int
	err := i.DB.Raw(`
		INSERT INTO carts (user_id)
		VALUES ($1) RETURNING id
	`, userID).Scan(&id).Error
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (i *cartRepository) AddLineItems(cartID, inventoryID, qty int) error {
	query := `
		INSERT INTO line_items (cart_id, product_id, quantity)
		VALUES ($1, $2, $3)
	`
	return i.DB.Exec(query, cartID, inventoryID, qty).Error
}

func (ad *cartRepository) CheckIfItemIsAlreadyAdded(cartID, inventoryID int) (bool, error) {
	var exists bool
	err := ad.DB.Raw(`
		SELECT EXISTS (
			SELECT 1 FROM line_items WHERE cart_id = $1 AND product_id = $2
		)
	`, cartID, inventoryID).Scan(&exists).Error
	if err != nil {
		return false, err
	}
	return exists, nil
}

func (cr *cartRepository) CheckCart(userID int) (bool, error) {
	var count int
	query := `
		SELECT COUNT(*) 
		FROM line_items 
		WHERE cart_id IN (
			SELECT id FROM carts WHERE user_id = $1
		)
	`
	err := cr.DB.Raw(query, userID).Scan(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}




// func (c *cartRepository) GetTotalPrice(userID uint) (float64, error) {
// 	var total float64
// 	err := c.DB.Table("carts").
// 		Select("COALESCE(SUM(product.price * carts.quantity), 0)").
// 		Joins("JOIN product ON carts.product_id = product.id").
// 		Where("carts.user_id = ?", userID).
// 		Scan(&total).Error
// 	if err != nil {
// 		return 0, err
// 	}
// 	return total, nil
// }



func (c *cartRepository) GetTotalPrice(userID uint) (float64, error) {
	var total float64
	err := c.DB.Table("line_items li").
		Select("COALESCE(SUM(p.price * li.quantity), 0)").
		Joins("JOIN product p ON li.product_id = p.id").
		Joins("JOIN carts c ON li.cart_id = c.id").
		Where("c.user_id = ?", userID).
		Scan(&total).Error
	if err != nil {
		return 0, err
	}
	return total, nil
}


func (c *cartRepository) ApplyCouponToCart(userID uint, couponID uint, discountPercentage float64) error {
	// Update cart with coupon information
	return c.DB.Model(&domain.Cart{}).
		Where("user_id = ?", userID).
		Updates(map[string]interface{}{
			"coupon_id":           couponID,
			"discount_percentage": discountPercentage,
		}).Error
}

func (c *cartRepository) IsCouponApplied(userID uint, couponID uint) (bool, error) {
	var count int64
	err := c.DB.Model(&domain.Cart{}).
		Where("user_id = ? AND coupon_id = ?", userID, couponID).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
