package repository

import (
	"CrocsClub/pkg/domain"
	repoInterfaces "CrocsClub/pkg/repository/interfaces"
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

type wishlistDB struct {
	DB *gorm.DB
}

func NewWishlistRepository(DB *gorm.DB) repoInterfaces.WishlistRepository {
	return &wishlistDB{DB}
}

// Implement the methods as per the interface
func (wh *wishlistDB) AddToWishlist(ctx context.Context, userID, productID uint) error {

	fmt.Println("Adding to wishlist:", userID, productID)
	var count int64
	wh.DB.Model(&domain.Wishlist{}).Where("user_id = ? AND product_id = ?", userID, productID).Count(&count)
	if count > 0 {
		return errors.New("product already in wishlist")
	}
	return wh.DB.Create(&domain.Wishlist{UserID: userID, ProductID: productID}).Error
}

func (wh *wishlistDB) GetWishlistByUserID(ctx context.Context, userID uint) (*domain.Wishlist, error) {
	var wishlist domain.Wishlist
	query := `SELECT * FROM wish_list WHERE user_id = ? LIMIT 1`
	if err := wh.DB.Raw(query, userID).Scan(&wishlist).Error; err != nil {
		return nil, errors.New("failed to get wishlist by user id")
	}
	return &wishlist, nil
}

func (wh *wishlistDB) CreateWishlist(ctx context.Context, wishlist *domain.Wishlist) error {
	if err := wh.DB.Create(wishlist).Error; err != nil {
		return errors.New("failed to create wishlist")
	}
	return nil
}

func (wh *wishlistDB) RemoveFromWishlist(ctx context.Context, userID, productID uint) error {
	return wh.DB.Where("user_id = ? AND product_id = ?", userID, productID).Delete(&domain.Wishlist{}).Error
}

func (wh *wishlistDB) GetWishlistItems(ctx context.Context, userID uint) ([]domain.Wishlist, error) {
	var items []domain.Wishlist
	err := wh.DB.Where("user_id = ?", userID).Find(&items).Error
	return items, err
}
