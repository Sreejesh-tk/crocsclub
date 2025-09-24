package handler

import (
	"CrocsClub/pkg/domain"
	services "CrocsClub/pkg/usecase/interfaces"
	"CrocsClub/pkg/utils/models"
	"CrocsClub/pkg/utils/response"
	"net/http"
	"strconv"
	"strings"
	"github.com/gin-gonic/gin"
)

type InventoryHandler struct {
	InventoryUseCase services.InventoryUseCase
}

func NewInventoryHandler(usecase services.InventoryUseCase) *InventoryHandler {
	return &InventoryHandler{
		InventoryUseCase: usecase,
	}
}

// @Summary Add Inventory (JSON)
// @Description Add a new inventory item using JSON format
// @Accept json
// @Produce json
// @security BearerTokenAuth
// @Tags Admin Product Management
// @Param request body models.AddInventories true "Inventory details in JSON format"
// @Success 200 {object} response.Response "Successfully added Product"
// @Failure 400 {object} response.Response "Invalid request format or fields provided in the wrong format"
// @Failure 500 {object} response.Response "Failed to add the product"
// @Router /admin/inventories/json [post]
// @Summary Add Inventory (JSON)
// @Description Add a new inventory item using JSON format
// @Accept json
// @Produce json
// @security BearerTokenAuth
// @Tags Admin Product Management
// @Param request body models.AddInventories true "Inventory details in JSON format"
// @Success 200 {object} response.Response "Successfully added Product"
// @Failure 400 {object} response.Response "Invalid request format or fields provided in the wrong format"
// @Failure 500 {object} response.Response "Failed to add the product"
// @Router /admin/inventories/json [post]
func (i *InventoryHandler) AddInventoryJSON(c *gin.Context) {
	var inventory models.AddInventories

	// Bind and validate JSON payload
	if err := c.ShouldBindJSON(&inventory); err != nil {
		errRes := response.ClientResponse(http.StatusBadRequest, "Invalid JSON format", nil, err.Error())
		c.JSON(http.StatusBadRequest, errRes)
		return
	}

	// Additional validation
	if inventory.CategoryID <= 0 {
		errRes := response.ClientResponse(http.StatusBadRequest, "Valid category_id is required", nil, "category_id must be positive")
		c.JSON(http.StatusBadRequest, errRes)
		return
	}

	if inventory.ProductName == "" {
		errRes := response.ClientResponse(http.StatusBadRequest, "product_name is required", nil, "product_name missing")
		c.JSON(http.StatusBadRequest, errRes)
		return
	}

	if inventory.Size == "" {
		errRes := response.ClientResponse(http.StatusBadRequest, "size is required", nil, "size missing")
		c.JSON(http.StatusBadRequest, errRes)
		return
	}
    
	if inventory.Stock < 0 {
		errRes := response.ClientResponse(http.StatusBadRequest, "valid stock quantity is required", nil, "stock cannot be negative")
		c.JSON(http.StatusBadRequest, errRes)
		
		return
	}

	if inventory.Price <= 0 {
		errRes := response.ClientResponse(http.StatusBadRequest, "valid price is required", nil, "price must be positive")
		c.JSON(http.StatusBadRequest, errRes)
		return
	}

	// Process the inventory
	productResponse, err := i.InventoryUseCase.AddInventory(inventory)
	if err != nil {
		// More specific error handling
		if strings.Contains(err.Error(), "encode") {
			errRes := response.ClientResponse(http.StatusInternalServerError, 
				"Database type mismatch", nil, 
				"Check your database schema - likely numeric field being treated as string")
			c.JSON(http.StatusInternalServerError, errRes)
			return
		}
		errRes := response.ClientResponse(http.StatusBadRequest, "Could not add the product", nil, err.Error())
		c.JSON(http.StatusBadRequest, errRes)
		return
	}

	successRes := response.ClientResponse(http.StatusOK, "Successfully added Product", productResponse, nil)
	c.JSON(http.StatusOK, successRes)
}

// @Summary List Products
// @Description Get a paginated list of products.
// @Accept json
// @Produce json
// @Tags Admin Product Management
// @Param page query int false "Page number for pagination (default: 1)"
// @Param per_page query int false "Number of products per page (default: 5)"
// @Success 200 {object} response.Response "Product list retrieved successfully"
// @Failure 400 {object} response.Response "Invalid request format or fields provided in the wrong format"
// @Failure 500 {object} response.Response "Failed to retrieve the product list"
// @Router /admin/inventories [get]
func (i *InventoryHandler) ListProducts(c *gin.Context) {

	pageNo := c.DefaultQuery("page", "1")
	pageList := c.DefaultQuery("per_page", "5")
	pageNoInt, err := strconv.Atoi(pageNo)
	if err != nil {
		errRes := response.ClientResponse(http.StatusBadRequest, "Product cannot be displayed", nil, err.Error())
		c.JSON(http.StatusBadRequest, errRes)
		return
	}
	pageListInt, err := strconv.Atoi(pageList)
	if err != nil {
		errRes := response.ClientResponse(http.StatusBadRequest, "Product cannot be displayed", nil, err.Error())
		c.JSON(http.StatusBadRequest, errRes)
	}

	products_list, err := i.InventoryUseCase.ListProducts(pageNoInt, pageListInt)

	if err != nil {
		errRes := response.ClientResponse(http.StatusBadRequest, "Product cannot be displayed", nil, err.Error())
		c.JSON(http.StatusBadRequest, errRes)
		return
	}

	message := "product list ended"

	successRes := response.ClientResponse(http.StatusOK, message, products_list, nil)
	c.JSON(http.StatusOK, successRes)
}

func (u *InventoryHandler) EditInventory(c *gin.Context) {
	var inventory domain.Inventories

	id := c.Query("inventory_id")
	idInt, err := strconv.Atoi(id)

	if err != nil {
		errRes := response.ClientResponse(http.StatusBadRequest, "problems in the id", nil, err.Error())
		c.JSON(http.StatusBadRequest, errRes)
		return
	}

	if err := c.BindJSON(&inventory); err != nil {
		errRes := response.ClientResponse(http.StatusBadRequest, "fields are in the wrong format", nil, err.Error())
		c.JSON(http.StatusBadRequest, errRes)
		return
	}

	modInventory, err := u.InventoryUseCase.EditInventory(inventory, idInt)
	if err != nil {
		errRes := response.ClientResponse(http.StatusBadRequest, "could not edit the product", nil, err.Error())
		c.JSON(http.StatusBadRequest, errRes)
		return
	}

	successRes := response.ClientResponse(http.StatusOK, "sucessfully edited products", modInventory, nil)
	c.JSON(http.StatusOK, successRes)
}

// @Summary Delete Inventory
// @Description Delete an existing inventory item.
// @Accept json
// @Produce json
// @security BearerTokenAuth
// @Tags Admin Product Management
// @Param id query string true "ID of the inventory item to delete"
// @Success 200 {object} response.Response "Inventory item successfully deleted"
// @Failure 400 {object} response.Response "Invalid request format or fields provided in the wrong format"
// @Failure 404 {object} response.Response "Inventory item not found"
// @Failure 500 {object} response.Response "Failed to delete the inventory item"
// @Router /admin/inventories [delete]
func (u *InventoryHandler) DeleteInventory(c *gin.Context) {

	inventoryID := c.Query("id")

	err := u.InventoryUseCase.DeleteInventory(inventoryID)
	if err != nil {
		errRes := response.ClientResponse(http.StatusBadRequest, "fields are provided in wrong format", nil, err.Error())
		c.JSON(http.StatusBadRequest, errRes)
		return
	}
	successRes := response.ClientResponse(http.StatusOK, "Sucessfully deleted the product", nil, nil)
	c.JSON(http.StatusOK, successRes)
}

// @Summary Update Inventory
// @Description Update the stock of an existing inventory item.
// @Accept json
// @Produce json
// @security BearerTokenAuth
// @Tags Admin Product Management
// @Param body body models.InventoryUpdate true "Inventory update details in JSON format"
// @Success 200 {object} response.Response "Inventory stock successfully updated"
// @Failure 400 {object} response.Response "Invalid request format or fields provided in the wrong format"
// @Failure 404 {object} response.Response "Inventory item not found"
// @Failure 500 {object} response.Response "Failed to update the inventory stock"
// @Router /admin/inventories/stock [put]
func (i *InventoryHandler) UpdateInventory(c *gin.Context) {

	var p models.InventoryUpdate

	if err := c.BindJSON(&p); err != nil {
		errRes := response.ClientResponse(http.StatusBadRequest, "fileds are provided in wrong format", nil, err.Error())
		c.JSON(http.StatusBadRequest, errRes)
		return
	}
	a, err := i.InventoryUseCase.UpdateInventory(p.Productid, p.Stock)
	if err != nil {
		errRes := response.ClientResponse(http.StatusBadRequest, "Could  not update the inventory stock", nil, err.Error())
		c.JSON(http.StatusBadRequest, errRes)
		return
	}

	successRes := response.ClientResponse(http.StatusOK, "Sucessfully upadated inventory stock", a, nil)
	c.JSON(http.StatusOK, successRes)
}

func (i *InventoryHandler) ShowIndividualProducts(c *gin.Context) {

	id := c.Query("id")
	product, err := i.InventoryUseCase.ShowIndividualProducts(id)

	if err != nil {
		errorRes := response.ClientResponse(http.StatusBadRequest, "path variables in wrong format", nil, err.Error())
		c.JSON(http.StatusBadRequest, errorRes)
		return
	}

	successRes := response.ClientResponse(http.StatusOK, "Product details retrieved successfully", product, nil)
	c.JSON(http.StatusOK, successRes)
}

// @Summary Search Products
// @Description Retrieve product details based on a prefix search for the product name.
// @Accept json
// @Produce json
// @Tags User Product Management
// @Param body body models.SearchItems true "Prefix for product name search"
// @Success 200 {object} response.Response "Product details retrieved successfully"
// @Failure 400 {object} response.Response "Invalid request format or fields provided in the wrong format"
// @Failure 500 {object} response.Response "Could not retrieve products by prefix search"
// @Router /user/product/search [post]
func (i *InventoryHandler) SearchProducts(c *gin.Context) {

	var prefix models.SearchItems

	if err := c.ShouldBindJSON(&prefix); err != nil {
		errRes := response.ClientResponse(http.StatusBadRequest, "fields provided are in wrong format", nil, err.Error())
		c.JSON(http.StatusBadRequest, errRes)
		return
	}

	productDetails, err := i.InventoryUseCase.SearchProductsOnPrefix(prefix.ProductName)

	if err != nil {
		errRes := response.ClientResponse(http.StatusInternalServerError, "could not retrive products by prefix search", nil, err.Error())
		c.JSON(http.StatusInternalServerError, errRes)
		return
	}
	successRes := response.ClientResponse(http.StatusOK, "Successfully retrived all details", productDetails, nil)
	c.JSON(http.StatusOK, successRes)
}

// @Summary Filter Products by Category
// @Description Retrieve a list of products based on the specified category ID.
// @Accept json
// @Produce json
// @security BearerTokenAuth
// @Tags User Product Management
// @Param category_id query int true "Category ID for filtering products"
// @Success 200 {object} response.Response "Products list retrieved successfully"
// @Failure 400 {object} response.Response "Invalid category ID or products cannot be displayed"
// @Failure 500 {object} response.Response "Error in retrieving products"
// @Router /user/product/filter [get]
func (i *InventoryHandler) FilterCategory(c *gin.Context) {

	CategoryId := c.Query("category_id")
	CategoryIdInt, err := strconv.Atoi(CategoryId)

	if err != nil {
		errRes := response.ClientResponse(http.StatusBadRequest, "products Cannot be displayed", nil, err.Error())
		c.JSON(http.StatusBadRequest, errRes)
		return
	}

	product_list, err := i.InventoryUseCase.FilterByCategory(CategoryIdInt)
	if err != nil {
		errRes := response.ClientResponse(http.StatusBadRequest, "products cannot be displayed", nil, err.Error())
		c.JSON(http.StatusBadRequest, errRes)
		return
	}

	sucessRes := response.ClientResponse(http.StatusOK, "Products List", product_list, nil)
	c.JSON(http.StatusOK, sucessRes)

}

// @Summary Filter products by price range
// @Description Retrieve products within the specified minimum and maximum price range. Both parameters are required.
// @Tags Inventory Management
// @Accept json
// @Produce json
// @Param min_price query int true "Minimum price value" minimum(0)
// @Param max_price query int true "Maximum price value" minimum(0)
// @Success 200 {object} response.Response "Successfully retrieved filtered products list"
// @Failure 400 {object} response.Response "Both min_price and max_price parameters are required"
// @Failure 400 {object} response.Response "Invalid minimum price format"
// @Failure 400 {object} response.Response "Invalid maximum price format"
// @Failure 400 {object} response.Response "Products cannot be displayed"
// @Router /inventory/filter-by-price [get]
func (i *InventoryHandler) Filterprice(c *gin.Context) {
	// Get both min and max price parameters
	minPriceStr := c.Query("min_price")
	maxPriceStr := c.Query("max_price")

	// Validate that both parameters are provided
	if minPriceStr == "" || maxPriceStr == "" {
		errRes := response.ClientResponse(http.StatusBadRequest, "Both min_price and max_price parameters are required", nil, "missing parameters")
		c.JSON(http.StatusBadRequest, errRes)
		return
	}

	// Convert to integers
	minPrice, err := strconv.Atoi(minPriceStr)
	if err != nil {
		errRes := response.ClientResponse(http.StatusBadRequest, "Invalid minimum price", nil, err.Error())
		c.JSON(http.StatusBadRequest, errRes)
		return
	}

	maxPrice, err := strconv.Atoi(maxPriceStr)
	if err != nil {
		errRes := response.ClientResponse(http.StatusBadRequest, "Invalid maximum price", nil, err.Error())
		c.JSON(http.StatusBadRequest, errRes)
		return
	}

	// Call usecase with both min and max prices
	product_list, err := i.InventoryUseCase.FilterByPrice(minPrice, maxPrice)
	if err != nil {
		errRes := response.ClientResponse(http.StatusBadRequest, "Products cannot be displayed", nil, err.Error())
		c.JSON(http.StatusBadRequest, errRes)
		return
	}

	successRes := response.ClientResponse(http.StatusOK, "Products List", product_list, nil)
	c.JSON(http.StatusOK, successRes)
}

// @Summary Filter products by minimum and maximum price
// @Description Retrieve a list of products filtered within the specified price range
// @Tags Inventory Management
// @Accept json
// @Produce json
// @Param min_price query int false "Minimum price filter (default: 0)" default(0) minimum(0)
// @Param max_price query int false "Maximum price filter (default: 9999999)" default(9999999) minimum(0)
// @Success 200 {object} response.Response "Successfully retrieved filtered products list"
// @Failure 400 {object} response.Response "Invalid price parameters"
// @Failure 400 {object} response.Response "Products cannot be displayed"
// @Router /inventory/filter [get]

func (i *InventoryHandler) Filterbyprices(c *gin.Context) {
    minPriceStr := c.DefaultQuery("min_price", "0")
    maxPriceStr := c.DefaultQuery("max_price", "9999999")
    
    minPrice, err := strconv.Atoi(minPriceStr)
    if err != nil {
        errRes := response.ClientResponse(http.StatusBadRequest, "Invalid minimum price", nil, err.Error())
        c.JSON(http.StatusBadRequest, errRes)
        return
    }

    maxPrice, err := strconv.Atoi(maxPriceStr)
    if err != nil {
        errRes := response.ClientResponse(http.StatusBadRequest, "Invalid maximum price", nil, err.Error())
        c.JSON(http.StatusBadRequest, errRes)
        return
    }

    // Call usecase method (make sure it's FilterByPrices, not FilterByprice)
    product_list, err := i.InventoryUseCase.FilterByPrices(minPrice, maxPrice)
    if err != nil {
        errRes := response.ClientResponse(http.StatusBadRequest, "Products cannot be displayed", nil, err.Error())
        c.JSON(http.StatusBadRequest, errRes)
        return
    }

    successRes := response.ClientResponse(http.StatusOK, "Products List", product_list, nil)
    c.JSON(http.StatusOK, successRes)
}