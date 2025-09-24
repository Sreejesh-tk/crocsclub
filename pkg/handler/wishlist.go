package handler

import (
	"fmt"
	"net/http"

	"CrocsClub/pkg/usecase/interfaces"
	"CrocsClub/pkg/utils/response"
	"strconv"

	"github.com/gin-gonic/gin"
)

type WishlistHandler struct {
	wishlistUseCase interfaces.WishlistUseCase
}

func NewWishlistHandler(usecase interfaces.WishlistUseCase) *WishlistHandler {
	return &WishlistHandler{
		wishlistUseCase: usecase,
	}
}

type WishlistRequest struct {
	UserID uint `json:"user_id" binding:"required"`
}

// @Summary Add item to wishlist
// @Description Add a product to the authenticated user's wishlist using product ID
// @Tags Wishlist Management
// @Accept json
// @Produce json
// @Security BearerTokenAuth
// @Param id path int true "Product Inventory ID" Format(uint) minimum(1)
// @Success 200 {object} response.Response "Successfully added to wishlist"
// @Failure 400 {object} response.Response "Invalid product ID format"
// @Failure 400 {object} response.Response "Something went wrong while adding to wishlist"
// @Failure 401 {object} response.Response "User not authorized"
// @Failure 500 {object} response.Response "Invalid user ID format"
// @Router /wishlist/{id} [post]
func (h *WishlistHandler) AddToWishList(ctx *gin.Context) {
	paramsID := ctx.Param("id")
	inventoryID, err := strconv.Atoi(paramsID)
	//  fmt.Printf("productID",productID),
	if err != nil {
		ctx.JSON(http.StatusBadRequest, response.Response{
			StatusCode: http.StatusBadRequest,
			Message:    "Invalid product ID",
			Data:       nil,
			Error:      err.Error(),
		})
		return
	}
	idValue, exists := ctx.Get("id")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, response.Response{
			StatusCode: http.StatusUnauthorized,
			Message:    "User not authorized",
			Data:       nil,
			Error:      "user ID not found in context",
		})
		return
	}
	userID, ok := idValue.(int)
	if !ok {
		ctx.JSON(http.StatusInternalServerError, response.Response{
			StatusCode: http.StatusInternalServerError,
			Message:    "Invalid user ID format",
			Data:       nil,
			Error:      "type assertion to int failed",
		})
		return
	}
	fmt.Println("inventory", inventoryID)

	err = h.wishlistUseCase.AddToWishlist(ctx, uint(userID), uint(inventoryID))
	if err != nil {

		ctx.JSON(http.StatusBadRequest, response.Response{
			StatusCode: http.StatusBadRequest,
			Message:    "Something went wrong",
			Data:       nil,
			Error:      err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, response.Response{
		StatusCode: http.StatusOK,
		Message:    "Successfully added to wishlist",
		Data:       nil,
		Error:      nil,
	})
}

// RemoveFromWishList godoc
// @summary api to remove a product from wish list
// @descritpion user can remove a product from wish list
// @security ApiKeyAuth
// @id RemoveFromWishList
// @tags Wishlist
// @Param product_id path string true "product_id"
// @Router /Removewishlist/{product_id} [delete]
// @Success 200 {object} response.Response{} "successfully removed product item from wishlist"
// @Failure 400 {object} response.Response{} "invalid input"

func (h *WishlistHandler) RemoveFromWishList(ctx *gin.Context) {
	paramsId := ctx.Param("id")
	productID, err := strconv.Atoi(paramsId)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, response.Response{
			StatusCode: 400,
			Message:    "some err to convert",
			Data:       nil,
			Error:      err.Error(),
		})
		return
	}
	idValue, exists := ctx.Get("id")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, response.Response{
			StatusCode: http.StatusUnauthorized,
			Message:    "User not authorized",
			Data:       nil,
			Error:      "user ID not found in context",
		})
		return
	}
	userID, ok := idValue.(int)
	if !ok {
		ctx.JSON(http.StatusInternalServerError, response.Response{
			StatusCode: http.StatusInternalServerError,
			Message:    "Invalid user ID format",
			Data:       nil,
			Error:      "type assertion to int failed",
		})
		return
	}

	if err := h.wishlistUseCase.RemoveFromWishlist(ctx, uint(userID), uint(productID)); err != nil {
		ctx.JSON(http.StatusBadRequest, response.Response{
			StatusCode: 400,
			Message:    "something Went Wrong",
			Data:       nil,
			Error:      err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, response.Response{
		StatusCode: 200,
		Message:    "successfully remove from whishlist",
		Data:       nil,
		Error:      nil,
	})
}

// GetWishListI godoc
// @summary api get all wish list items of user
// @descritpion user get all wish list items
// @security ApiKeyAuth
// @id GetWishListI
// @tags Wishlist
// @Router /wishlist [get]
// @Success 200 "Successfully wish list items got"
// @Success 200 "Wish list is empty"
// @Failure 400  "faild to get user wish list items"
func (h *WishlistHandler) GetWishList(ctx *gin.Context) {
	idValue, exists := ctx.Get("id")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, response.Response{
			StatusCode: http.StatusUnauthorized,
			Message:    "User not authorized",
			Data:       nil,
			Error:      "user ID not found in context",
		})
		return
	}
	userID, ok := idValue.(int)
	if !ok {
		ctx.JSON(http.StatusInternalServerError, response.Response{
			StatusCode: http.StatusInternalServerError,
			Message:    "Invalid user ID format",
			Data:       nil,
			Error:      "type assertion to int failed",
		})
		return
	}
	wishList, err := h.wishlistUseCase.GetWishlistByUserID(ctx, uint(userID))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, response.Response{
			StatusCode: 400,
			Message:    "something Went Wrong",
			Data:       nil,
			Error:      err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, response.Response{
		StatusCode: 200,
		Message:    "successfully get the whishlist",
		Data:       wishList,
		Error:      nil,
	})
}
