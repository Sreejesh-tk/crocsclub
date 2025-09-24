package usecase

import (
	"CrocsClub/pkg/domain"
	interfaces "CrocsClub/pkg/repository/interfaces"
	usecaseInterfaces "CrocsClub/pkg/usecase/interfaces"
	"context"

	"github.com/pkg/errors"
)

type wishlistUseCase struct {
	wishlistrepo  interfaces.WishlistRepository
	inventoryRepo interfaces.InventoryRepository
}

func NewWishlistUseCase(
	wishlistRepo interfaces.WishlistRepository,
	inventoryRepo interfaces.InventoryRepository,
) usecaseInterfaces.WishlistUseCase { // Return interface instead of concrete type
	return &wishlistUseCase{
		wishlistrepo:  wishlistRepo,
		inventoryRepo: inventoryRepo,
	}
}

func (u *wishlistUseCase) AddToWishlist(ctx context.Context, userID, productID uint) error {
	product, err := u.inventoryRepo.FetchProductDetails(productID)
	if err != nil || product.ID == 0 {
		return errors.New("invalid product")
	}
	return u.wishlistrepo.AddToWishlist(ctx, userID, productID)
}

func (u *wishlistUseCase) RemoveFromWishlist(ctx context.Context, userID, productID uint) error {
	return u.wishlistrepo.RemoveFromWishlist(ctx, userID, productID)
}

func (u *wishlistUseCase) GetWishlistByUserID(ctx context.Context, userID uint) ([]domain.Wishlist, error) {
	return u.wishlistrepo.GetWishlistItems(ctx, userID)
}
