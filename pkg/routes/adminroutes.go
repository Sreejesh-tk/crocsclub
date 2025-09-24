package routes

import (
	"CrocsClub/pkg/handler"
	"CrocsClub/pkg/middleware"

	"github.com/gin-gonic/gin"
)
func AdminRoutes(engine *gin.RouterGroup, adminHandler *handler.AdminHandler, categoryHandler *handler.CategoryHandler, inventoryHandler *handler.InventoryHandler, orderHandler *handler.OrderHandler, couponHandler *handler.CouponHandler, offerHandler *handler.OfferHandler,paymentHandler *handler.PaymentHandler) {
	engine.POST("/adminlogin", adminHandler.LoginHandler)
	engine.Use(middleware.AdminAuthMiddleware)
	engine.GET("/inventories", inventoryHandler.ListProducts)
	{
		usermanagement := engine.Group("/users")
		{
			usermanagement.GET("/", adminHandler.GetUsers)
			usermanagement.PUT("/block", adminHandler.BlockUser)
			usermanagement.PUT("/unblock", adminHandler.UnBlockUser)
		}

		categorymanagement := engine.Group("/category")
		{
			categorymanagement.GET("", categoryHandler.GetCategory)
			categorymanagement.POST("", categoryHandler.AddCategory)
			categorymanagement.PUT("", categoryHandler.UpdateCategory)
			categorymanagement.DELETE("", categoryHandler.DeleteCategory)

		}
		inventorymanagement := engine.Group("/inventories")
		{
			inventorymanagement.POST("", inventoryHandler.AddInventoryJSON)
			inventorymanagement.PUT("", inventoryHandler.EditInventory)
			inventorymanagement.DELETE("", inventoryHandler.DeleteInventory)
			inventorymanagement.PUT("/stock", inventoryHandler.UpdateInventory)

		}

		coupon := engine.Group("/coupon")
		{
			coupon.POST("", couponHandler.AddCoupon)
			coupon.GET("", couponHandler.GetCoupon)
			coupon.PATCH("", couponHandler.EditCoupon)
		}
		

		offer := engine.Group("offer")
		{
			offer.POST("/product-offer", offerHandler.AddProductOffer)
			offer.GET("/get-product-offer", offerHandler.GetProductOffer)
			offer.DELETE("/expire-product-offer", offerHandler.ExpireProductOffer)

			offer.POST("/category-offer", offerHandler.AddCategoryOffer)
			offer.GET("/get-category-offer", offerHandler.GetCategoryOffer)
			offer.DELETE("/expire-category-offer", offerHandler.ExpireCategoryOffer)
		}

		order := engine.Group("/order")
		{
			order.GET("/get", orderHandler.GetAdminOrders)
			order.POST("/status", orderHandler.ApproveOrder)

		}
		payment := engine.Group("/payment-method")
		{
			payment.POST("/pay", adminHandler.NewPaymentMethod)
			payment.GET("", adminHandler.ListPaymentMethods)
			payment.DELETE("", adminHandler.DeletePaymentMethod)
		}

	}
}
