package interfaces

import (
	"CrocsClub/pkg/domain"
	"context"
)

type WishlistRepository interface {
	AddToWishlist(ctx context.Context, userID, productID uint) error
	GetWishlistByUserID(ctx context.Context, userID uint) (*domain.Wishlist, error)
	CreateWishlist(ctx context.Context, wishlist *domain.Wishlist) error
	RemoveFromWishlist(ctx context.Context, userID, productID uint) error
	GetWishlistItems(ctx context.Context, userID uint) ([]domain.Wishlist, error)
}
