package repository
import (
	"CrocsClub/pkg/domain"
	"CrocsClub/pkg/repository/interfaces"
	"CrocsClub/pkg/utils/models"
	"errors"
	"fmt"
    "time"
	"gorm.io/gorm"
)

type couponRepository struct {
	DB *gorm.DB
}

func NewCouponRepository(db *gorm.DB) interfaces.CouponRepository {
	return &couponRepository{
		DB: db,
	}
}

func (cr *couponRepository) AddCoupon(coupon domain.Coupon) (models.CouponResp, error) {

	var couponRep models.CouponResp

	query := `INSERT INTO discount_coupon (name, is_available, discount_percentage, minimum_price) VALUES (?,?,?,?) RETURNING id,name,is_available, discount_percentage, minimum_price`

	err := cr.DB.Raw(query, coupon.Name, coupon.IsAvailable, coupon.DiscountPercentage, coupon.MinimumPrice).Scan(&couponRep).Error
	if err != nil {
		return models.CouponResp{}, errors.New("error in inserting")
	}
	return couponRep, nil
}

func (cr *couponRepository) CouponExist(name string) (bool, error) {
	var count int

	if err := cr.DB.Raw("select count(*) from discount_coupon where name=?", name).Scan(&count).Error; err != nil {
		return false, err
	}
	if count < 1 {
		return false, nil
	}
	return true, nil
}

func (cr *couponRepository) GetCoupon() ([]models.CouponResp, error) {
	var coupon []models.CouponResp
	if err := cr.DB.Raw("select * from discount_coupon").Scan(&coupon).Error; err != nil {
		return []models.CouponResp{}, errors.New("cannot retrive data")
	}
	return coupon, nil
}

func (cr *couponRepository) EditCoupon(Edit domain.Coupon) (models.CouponResp, error) {
	query := "UPDATE discount_coupon SET name=?, is_available=?, discount_percentage=?, minimum_price=? WHERE id=?"
	result := cr.DB.Exec(query, Edit.Name, Edit.IsAvailable, Edit.DiscountPercentage, Edit.MinimumPrice, Edit.Id)

	// Check for errors during the update
	if result.Error != nil {
		return models.CouponResp{}, fmt.Errorf("error in updating data: %v", result.Error)
	}

	// Check if any rows were affected by the update
	if result.RowsAffected == 0 {
		return models.CouponResp{}, errors.New("no rows were affected, coupon with the specified ID may not exist")
	}

	// Create a models.CouponResp instance from domain.Coupon
	couponResp := models.CouponResp{
		Id:                 Edit.Id,
		Name:               Edit.Name,
		IsAvailable:        Edit.IsAvailable,
		DiscountPercentage: Edit.DiscountPercentage,
		MinimumPrice:       Edit.MinimumPrice,
	}

	return couponResp, nil
}

func (cr *couponRepository) CheckCouponById(CouponId int) (bool, error) {
	var count int
	if err := cr.DB.Raw("select count(*) from discount_coupon where id=?", CouponId).Scan(&count).Error; err != nil {
		return false, err
	}
	if count < 1 {
		return false, nil
	}
	return true, nil
}
func (cr *couponRepository) GetCouponById(CouponId int) (models.CouponResp, error) {
	var coupon models.CouponResp
	if err := cr.DB.Raw("select * from discount_coupon where id=?", CouponId).Scan(&coupon).Error; err != nil {
		return models.CouponResp{}, errors.New("cannot retrive data")
	}
	return coupon, nil
}

func (c *couponRepository) GetCouponByCode(code string) (domain.Coupon, error) {
	var coupon domain.Coupon
	err := c.DB.Table("discount_coupon").Where("name = ?", code).First(&coupon).Error
	if err != nil {
		return domain.Coupon{}, err
	}
	return coupon, nil
}

// func (c *couponRepository) HasUserUsedCoupon(userID uint, couponID uint) (bool, error) {
// 	var count int64
// 	err := c.DB.Table("coupon_usages").
// 		Where("user_id = ? AND coupon_id = ?", userID, couponID).
// 		Count(&count).Error
// 	if err != nil {
// 		return false, err
// 	}
// 	return count > 0, nil
	
// }

func (c *couponRepository) HasUserUsedCoupon(userID uint, couponID uint) (bool, error) {
    var count int64
    err := c.DB.Table("coupon_usages").
        Where("user_id = ? AND coupon_id = ?", userID, couponID).
        Count(&count).Error
    if err != nil {
        return false, err
    }
    return count > 0, nil
}


func (c *couponRepository) RecordCouponUsage(userID uint, couponID uint) error {
	couponUsage := domain.CouponUsage{
		UserID:   userID,
		CouponID: couponID,
		UsedAt:   time.Now(),
	}
	return c.DB.Create(&couponUsage).Error
}

func (c *couponRepository) IsCouponApplied(userID uint) (bool, error) {
    var applied bool
    err := c.DB.Table("carts").
        Select("is_applied").
        Where("user_id = ?", userID).
        Scan(&applied).Error
    if err != nil {
        return false, err
    }
    return applied, nil
}

// func (c *couponRepository) MarkCouponAsApplied(userID uint, discount float64) error {
//     return c.DB.Table("carts").
//         Where("user_id = ?", userID).
//         Updates(map[string]interface{}{
//             "is_applied": true,
//             "discount":   discount,
//         }).Error
// }

func (c *couponRepository) MarkCouponAsApplied(userID uint, discount float64) error {
    return c.DB.Table("carts").
        Where("user_id = ?", userID).
        Updates(map[string]interface{}{
            "is_applied": true,
            "discount":   discount, // store the discount amount or calculated price
        }).Error
}


// func (c *couponRepository) RemoveCoupon(userID uint) error {
//     return c.DB.Table("carts").
//         Where("user_id = ?", userID).
//         Updates(map[string]interface{}{
//             "is_applied": false,
//             "discount":   0,
//         }).Error
// }

func (c *couponRepository) RemoveCoupon(userID uint) error {
    return c.DB.Table("carts").
        Where("user_id = ?", userID).
        Updates(map[string]interface{}{
            "is_applied": false,
            "discount":   0,
        }).Error
}
