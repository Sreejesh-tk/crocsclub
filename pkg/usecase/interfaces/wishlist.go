package interfaces

import (
	"CrocsClub/pkg/domain"
	"context"
)

type WishlistUseCase interface {
	AddToWishlist(ctx context.Context, userID, productID uint) error
	RemoveFromWishlist(ctx context.Context, userID, productID uint) error
	GetWishlistByUserID(ctx context.Context, userID uint) ([]domain.Wishlist, error)
}
