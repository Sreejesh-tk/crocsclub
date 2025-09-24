package routes

import (
	"CrocsClub/pkg/handler"
	"CrocsClub/pkg/middleware"

	"github.com/gin-gonic/gin"
)

func UserRoutes(
	engine *gin.RouterGroup,
	userHandler *handler.UserHandler,
	otpHandler *handler.OtpHandler,
	wishlistHandler *handler.WishlistHandler,
	inventoryHandler *handler.InventoryHandler,
	cartHandler *handler.CartHandler,
	orderHandler *handler.OrderHandler,
	walletHandler *handler.WalletHandler,
	paymentHandler *handler.PaymentHandler,
	couponHandler *handler.CouponHandler,
) {

	// Public routes (no auth)
	engine.GET("/login", userHandler.ServeLoginPage)
	engine.POST("/signup", userHandler.UserSignUp)
	engine.POST("/login", userHandler.LoginHandler)

	engine.POST("/otplogin", otpHandler.SendOTP)
	engine.POST("/verifyotp", otpHandler.VerifyOTP)
 

    engine.GET("/razorpay", paymentHandler.MakePaymentRazorPay)
	engine.POST("/status_update", paymentHandler.VerifyPayment)

	engine.GET("/home/list", inventoryHandler.ListProducts)

	// Protected routes (require auth)
	engine.Use(middleware.UserAuthMiddleware()) // ✅ FIXED

	
	// Add coupon route - place it in an appropriate group
	engine.POST("/apply-coupon", couponHandler.ApplyCouponToCart)



	// Profile-related routes
	profile := engine.Group("/profile")
	{
		profile.GET("/address", userHandler.GetAddress)
		profile.POST("/addaddress", userHandler.AddAddress)
		profile.GET("/details", userHandler.GetUserDetails)
		profile.POST("/wishlist/:id", wishlistHandler.AddToWishList)
		profile.DELETE("/wishlist", wishlistHandler.RemoveFromWishList)
		profile.GET("/wishlist", wishlistHandler.GetWishList)

		order := profile.Group("/order")
		{
			order.GET("/get", orderHandler.GetOrders)
			order.GET("/all", orderHandler.GetAllOrders)
			order.DELETE("", orderHandler.CancelOrder)
			order.PATCH("/return", orderHandler.ReturnOrder)
		}

		edit := profile.Group("/edit")
		{
			edit.PATCH("/", userHandler.Edit)
		}

		security := profile.Group("/security")
		{
			security.PUT("/change-password", userHandler.ChangePassword)
		}
	}

	// Home
	home := engine.Group("/home")
	{
		home.POST("/addcart", cartHandler.AddToCart)
	}

	// Cart
	cart := engine.Group("/cart")
	{
		cart.GET("/", userHandler.GetCart)
		cart.DELETE("/remove", userHandler.RemoveFromCart)
		cart.PUT("", userHandler.UpdateQuantity)
	}

	// Checkout
	checkout := engine.Group("/check-out")
	{
		checkout.GET("", cartHandler.CheckOut)
		checkout.POST("/order", orderHandler.OrderItemsFromCart)
		checkout.GET("/print", orderHandler.PrintInvoice)
	}

	// Wallet
	wallet := engine.Group("/wallet")
	{
		wallet.GET("", walletHandler.GetWallet)
		wallet.GET("/history", walletHandler.WalletHistory)
	}

	// Product
	product := engine.Group("/product")
	{
		product.GET("/filterprice", inventoryHandler.Filterprice)
		product.GET("/filterprices", inventoryHandler.Filterbyprices)
		
		product.GET("/filter", inventoryHandler.FilterCategory)
		product.POST("/search", inventoryHandler.SearchProducts)
	}
}
