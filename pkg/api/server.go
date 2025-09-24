package http

import (
	"CrocsClub/pkg/handler"
	"CrocsClub/pkg/routes"
	"log"
   
	"github.com/gin-gonic/gin"
	"github.com/gin-contrib/cors"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type ServerHTTP struct {
	engine *gin.Engine
}

func NewServerHTTP(userHandler *handler.UserHandler,
	adminHandler *handler.AdminHandler,
	categoryHandler *handler.CategoryHandler,
	otpHandler *handler.OtpHandler,
	inventoryHandler *handler.InventoryHandler,
	cartHandler *handler.CartHandler,
	orderHandler *handler.OrderHandler,
	walletHandler *handler.WalletHandler,
	couponHandler *handler.CouponHandler,
	offerHandler *handler.OfferHandler,
	wishlistHandler *handler.WishlistHandler,
	paymentHandler *handler.PaymentHandler,
) *ServerHTTP {
	engine := gin.New()

	engine.Use(gin.Logger())

	// Add CORS middleware
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{"http://localhost:8080", "http://127.0.0.1:8080"}
	config.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}
	config.AllowCredentials = true
	engine.Use(cors.New(config))
    
	// engine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	engine.LoadHTMLGlob("template/*")
	engine.GET("/validate-token", adminHandler.ValidateRefreshTokenAndCreateNewAccess)
	engine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	routes.UserRoutes(engine.Group("/user"), userHandler, otpHandler, wishlistHandler, inventoryHandler, cartHandler, orderHandler, walletHandler, paymentHandler,couponHandler)
	routes.AdminRoutes(engine.Group("/admin"), adminHandler, categoryHandler, inventoryHandler, orderHandler, couponHandler, offerHandler, paymentHandler)

	return &ServerHTTP{engine: engine}
}

func (sh *ServerHTTP) Start() {
	err := sh.engine.Run(":8080")
	if err != nil {
		log.Fatal("gin engine couldn't start")
	}
}