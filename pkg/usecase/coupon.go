package usecase

import (
	"CrocsClub/pkg/domain"
	repo "CrocsClub/pkg/repository/interfaces"
	"CrocsClub/pkg/usecase/interfaces"
	"CrocsClub/pkg/utils/models"
	"errors"
	"fmt"
	// "time"
)

type couponUseCase struct {
	couponRepo repo.CouponRepository
	cartRepo   repo.CartRepository
}

func NewCouponUsecase(couponRepo repo.CouponRepository, cartRepo repo.CartRepository) interfaces.CouponUseCase {
	return &couponUseCase{
		couponRepo: couponRepo,
		cartRepo:   cartRepo,
	}
}

func (cu *couponUseCase) AddCoupon(coupon domain.Coupon) (models.CouponResp, error) {
	if coupon.Name == "" {
		return models.CouponResp{}, errors.New("cannot put empty values in name")
	}
	if coupon.DiscountPercentage <= 0 || coupon.MinimumPrice <= 0 {
		return models.CouponResp{}, errors.New("values cannot be negative")
	}
	ok, err := cu.couponRepo.CouponExist(coupon.Name)
	if err != nil {
		return models.CouponResp{}, errors.New("failed to get coupon details")
	}
	if ok {
		return models.CouponResp{}, errors.New("coupon already exist")
	}
	couponResp, err := cu.couponRepo.AddCoupon(coupon)

	if err != nil {
		return models.CouponResp{}, errors.New("adding coupon failed")
	}
	return couponResp, nil
}
func (cu *couponUseCase) GetCoupon() ([]models.CouponResp, error) {
	couponResp, err := cu.couponRepo.GetCoupon()
	if err != nil {
		return []models.CouponResp{}, err
	}
	return couponResp, nil
}

func (cu *couponUseCase) EditCoupon(edit domain.Coupon) (models.CouponResp, error) {
	if edit.Name == "" {
		return models.CouponResp{}, errors.New("name cannot be empty")
	}

	if edit.DiscountPercentage < 1 || edit.MinimumPrice < 1 {
		return models.CouponResp{}, errors.New("discount percentage and minimum price must be greater than or equal to 1")
	}

	fmt.Println("coupon avilable", edit.IsAvailable)

	couponResp, err := cu.couponRepo.EditCoupon(edit)
	if err != nil {
		return models.CouponResp{}, fmt.Errorf("failed to edit coupon: %v", err)
	}

	return couponResp, nil
}





func (cu *couponUseCase) ApplyCouponToCart(userID uint, couponCode string) error {
	// 1. Validate coupon exists and is active
	coupon, err := cu.couponRepo.GetCouponByCode(couponCode)
	if err != nil {
		return errors.New("coupon not found")
	}

	if !coupon.IsAvailable {
		return errors.New("coupon is not available")
	}

	// 2. Get user's cart total
	//   fmt.Printf("DEBUG: GetTotalPrice failed for user %d: %v\n", userID, err)
	cartTotal, err := cu.cartRepo.GetTotalPrice(userID)
	if err != nil {
		return errors.New("failed to get cart total")
	}

	// 3. Check minimum price requirement
	// if cartTotal < coupon.MinimumPrice {
	// 	return fmt.Errorf("cart total must be at least %.2f to apply this coupon", coupon.MinimumPrice)
	// }

	// 3. Check minimum price requirement
	if coupon.Id != 0 { // means user applied a coupon
	if cartTotal < coupon.MinimumPrice {
		return fmt.Errorf("cart total must be at least %.2f to apply this coupon", coupon.MinimumPrice)
	}
}


	// 4. Check if user has already used this coupon
	hasUsed, err := cu.couponRepo.HasUserUsedCoupon(userID, coupon.Id)
	if err != nil {
		return errors.New("failed to check coupon usage")
	}

	if hasUsed {
		return errors.New("you have already used this coupon")
	}

	// 5. Check if coupon is already applied to cart
	hasApplied, err := cu.cartRepo.IsCouponApplied(userID, coupon.Id)
	if err != nil {
		return errors.New("failed to check coupon application status")
	}

	if hasApplied {
		return errors.New("coupon is already applied to your cart")
	}

	// 6. Apply coupon to cart
	discountPercentage := float64(coupon.DiscountPercentage)
	err = cu.cartRepo.ApplyCouponToCart(userID, coupon.Id, discountPercentage)
	if err != nil {
		return errors.New("failed to apply coupon to cart")
	}

	// 7. Record coupon usage
	err = cu.couponRepo.RecordCouponUsage(userID, coupon.Id)
	if err != nil {
		fmt.Printf("Warning: failed to record coupon usage: %v\n", err)
	}

	return nil
}