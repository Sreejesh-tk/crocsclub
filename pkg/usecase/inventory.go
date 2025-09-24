package usecase

import (
	"CrocsClub/pkg/domain"
	helper_interface "CrocsClub/pkg/helper/interface"
	interfaces "CrocsClub/pkg/repository/interfaces"
	usecase "CrocsClub/pkg/usecase/interfaces"
	"CrocsClub/pkg/utils/models"
	"errors"
	"fmt"

	"strings"
)

type inventoryUseCase struct {
	repository interfaces.InventoryRepository
	helper     helper_interface.Helper
	catrepo    interfaces.CategoryRepository
}

func NewInventoryUseCase(repo interfaces.InventoryRepository, h helper_interface.Helper, catrepo interfaces.CategoryRepository) usecase.InventoryUseCase {
	return &inventoryUseCase{
		repository: repo,
		helper:     h,
		catrepo:    catrepo,
	}
}

func (i *inventoryUseCase) AddInventory(inventory models.AddInventories) (models.ProductsResponse, error) {

	fmt.Println("inventory.CategoryID", inventory.CategoryID)
	if ok, _ := i.catrepo.CategoryExists(inventory.CategoryID); !ok {
		return models.ProductsResponse{}, errors.New("category does not exist")
	}

	if ok, _ := i.repository.CheckInventoryByCatAndName(inventory.CategoryID, inventory.ProductName); ok {
		return models.ProductsResponse{}, errors.New("already added")
	}
	productname, err := i.helper.ValidateAlphabets(inventory.ProductName)
	if err != nil {
		return models.ProductsResponse{}, err
	}

	if !productname {
		return models.ProductsResponse{}, errors.New("invalid format for name")
	}

	productResponse, err := i.repository.AddInventory(inventory)
	if err != nil {
		return models.ProductsResponse{}, err
	}
	return productResponse, err
}

func (i *inventoryUseCase) ListProducts(pageNo, pageList int) ([]models.ProductsResponse, error) {
	offset := (pageNo - 1) * pageList
	productList, err := i.repository.ListProducts(pageList, offset)
	if err != nil {
		return []models.ProductsResponse{}, err
	}

	// Assuming productList is of type []models.ProductsResponseDisp
	var convertedProductList []models.ProductsResponse
	for _, product := range productList {
		convertedProductList = append(convertedProductList, models.ProductsResponse(product))
	}

	return convertedProductList, nil
}

func (usecase *inventoryUseCase) EditInventory(inventory domain.Inventories, id int) (domain.Inventories, error) {
	modInventory, err := usecase.repository.EditInventory(inventory, id)
	if err != nil {
		return domain.Inventories{}, err
	}
	return modInventory, nil
}

func (usecase *inventoryUseCase) DeleteInventory(inventoryID string) error {

	err := usecase.repository.DeleteInventory(inventoryID)
	if err != nil {
		return err
	}
	return nil
}

func (i inventoryUseCase) UpdateInventory(pid int, stock int) (models.InventoryResponse, error) {
	var res models.InventoryResponse
	if stock <= 0 {
		return models.InventoryResponse{}, errors.New("invalid input")
	}

	result, err := i.repository.CheckInventory(pid)
	if err != nil {
		return models.InventoryResponse{}, err
	}

	if !result {
		return models.InventoryResponse{}, errors.New("there is no inventory as you mentioned")
	}

	newcat, err := i.repository.UpdateInventory(pid, stock)
	if err != nil {
		return models.InventoryResponse{}, err
	}
	res.ProductID = int(newcat.ID)
	res.Stock = newcat.Stock

	return res, err
}

func (i *inventoryUseCase) ShowIndividualProducts(id string) (models.ProductsResponse, error) {

	product, err := i.repository.ShowIndividualProducts(id)
	if err != nil {
		return models.ProductsResponse{}, err
	}

	return product, nil
}

func (i *inventoryUseCase) SearchProductsOnPrefix(prefix string) ([]models.ProductsResponse, error) {
	if prefix == "" {
		return []models.ProductsResponse{}, errors.New("name should not be empty")
	}

	inventoryList, err := i.repository.GetInventory(prefix)

	if err != nil {
		return nil, err
	}

	var filteredProducts []models.ProductsResponse

	for _, product := range inventoryList {
		if strings.HasPrefix(strings.ToLower(product.ProductName), strings.ToLower(prefix)) {
			filteredProducts = append(filteredProducts, product)
		}
	}

	if len(filteredProducts) == 0 {
		return nil, errors.New("no items are matching")
	}

	return filteredProducts, nil
}

func (i *inventoryUseCase) FilterByCategory(CategoryIdInt int) ([]models.ProductsResponse, error) {
	product_list, err := i.repository.FilterByCategory(CategoryIdInt)

	if err != nil {
		return []models.ProductsResponse{}, err
	}

	return product_list, nil
}

func (i *inventoryUseCase) FilterByPrice(minPrice, maxPrice int) ([]models.ProductsResponse, error) {
    product_list, err := i.repository.FilterByPrice(minPrice, maxPrice)
    if err != nil {
        return []models.ProductsResponse{}, err
    }
    return product_list, nil
}

func (i *inventoryUseCase) FilterByprice(minPrice, maxPrice int) ([]models.ProductsResponse, error) {
    // Remove any validation that requires both parameters
    // Your handler already does the validation
    
    product_list, err := i.repository.FilterByPrice(minPrice, maxPrice)
    if err != nil {
        return []models.ProductsResponse{}, fmt.Errorf("error filtering products by price: %w", err)
    }

    return product_list, nil
}

func (i *inventoryUseCase) FilterByPrices(minPrice, maxPrice int) ([]models.ProductsResponse, error) {
    product_list, err := i.repository.FilterByPrices(minPrice, maxPrice)
    if err != nil {
        return []models.ProductsResponse{}, fmt.Errorf("error filtering products by price: %w", err)
    }
    return product_list, nil
}