//go:build wireinject
// +build wireinject
package di

import (
	http "CrocsClub/pkg/api"
	"CrocsClub/pkg/handler"
	config "CrocsClub/pkg/config"
	db "CrocsClub/pkg/db"
	"CrocsClub/pkg/helper"
	repository "CrocsClub/pkg/repository"
	usecase "CrocsClub/pkg/usecase"
	"github.com/google/wire"

	
)

func InitializeAPI(cfg config.Config) (*http.ServerHTTP, error) {
	wire.Build(
		db.ConnectDatabase,

		repository.NewUserRepository,
		repository.NewAdminRepository,
		repository.NewOtpRepository,
		repository.NewCategoryRepository,
		repository.NewInventoryRepository,
		repository.NewOrderRepository,
		repository.NewCartRepository,
		repository.NewWalletRepository,
		repository.NewCouponRepository,
		repository.NewOfferRepository,
		repository.NewWishlistRepository,
		repository.NewPaymentRepository,
		

		usecase.NewUserUseCase,
		usecase.NewAdminUseCase,
		usecase.NewOtpUseCase,
		usecase.NewCategoryUseCase,
		usecase.NewInventoryUseCase,
		usecase.NewOrderUseCase,
		usecase.NewCartUseCase,
		usecase.NewWishlistUseCase,
		usecase.NewWalletUseCase,
		usecase.NewCouponUsecase,
		usecase.NewOfferUsecase,
		usecase.NewPaymentUseCase,

		handler.NewUserHandler,
		handler.NewAdminHandler,
		handler.NewOtpHandler,
		handler.NewCategoryHandler,
		handler.NewInventoryHandler,
		handler.NewOrderHandler,
		handler.NewCartHandler,
		handler.NewWishlistHandler,
		handler.NewWalletHandler,
		handler.NewCouponHandler,
		handler.NewOfferHandler,
		handler.NewPaymentHandler,

		helper.NewHelper,

		http.NewServerHTTP,
	)

	return &http.ServerHTTP{}, nil
}
