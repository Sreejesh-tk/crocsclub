package repository

import (
	"CrocsClub/pkg/domain"
	"CrocsClub/pkg/repository/interfaces"
	"CrocsClub/pkg/utils/models"
	"errors"
	"fmt"
	"strconv"
    "strings"
	"gorm.io/gorm"
)

type inventoryRepository struct {
	DB *gorm.DB
}

func NewInventoryRepository(DB *gorm.DB) interfaces.InventoryRepository {
	return &inventoryRepository{DB}
}

func (i *inventoryRepository) AddInventory(inventory models.AddInventories) (models.ProductsResponse, error) {
	var product models.ProductsResponse

	err := i.DB.Raw(`
		INSERT INTO product 
		(category_id, product_name, size, stock, price) 
		VALUES (?, ?, ?, ?, ?)
		RETURNING id as product_id, category_id, product_name, size, stock, price`,
		inventory.CategoryID,
		inventory.ProductName,
		inventory.Size,
		inventory.Stock,
		inventory.Price,
	).Scan(&product).Error

	if err != nil {
		return models.ProductsResponse{}, fmt.Errorf("failed to add product: %w", err)
	}

	return product, nil
}
func (prod *inventoryRepository) ImageUploader(inventoryID int, url string) error {
	err := prod.DB.Exec("insert into images (inventory_id,url) values (?,?)", inventoryID, url).Error
	if err != nil {
		return errors.New("error on updating data base")
	}
	return nil
}

func (prod *inventoryRepository) ListProducts(pageList, offset int) ([]models.ProductsResponseDisp, error) {
	product_list := []models.ProductsResp{}

	query := `SELECT
	i.id AS id,
	i.category_id,
	c.category_name,
	i.product_name,
	i.size,
	i.price,
	i.stock
FROM
	product i
left JOIN
		category c ON p.category_id = c.id 
  LIMIT $1 OFFSET $2`
	err := prod.DB.Raw(query, pageList, offset).Scan(&product_list).Error

	if err != nil {
		return []models.ProductsResponseDisp{}, errors.New("error checking Product details")
	}

	var updatedproductDetails []models.ProductsResponseDisp
	var url []string
	for _, p := range product_list {
		err := prod.DB.Raw(`SELECT url FROM Images WHERE product_id=?`, p.ID).Scan(&url).Error
		if err != nil {
			return []models.ProductsResponseDisp{}, err
		}

		// Convert models.ProductsResp to models.ProductsResponseDisp
		updatedProduct := models.ProductsResponseDisp{
			ID:          p.ID,
			CategoryID:  p.CategoryID,
			ProductName: p.ProductName,
			Size:        p.Size,
			Price:       p.Price,
			Stock:       p.Stock,
		}

		updatedproductDetails = append(updatedproductDetails, updatedProduct)
	}

	return updatedproductDetails, nil

	// return product_list, nil
}

func (db *inventoryRepository) EditInventory(inventory domain.Inventories, id int) (domain.Inventories, error) {

	var modInventory domain.Inventories

	query := "UPDATE product SET category_id = ?, product_name = ?, size = ?, stock = ?, price = ? WHERE id = ?"

	if err := db.DB.Exec(query, inventory.CategoryID, inventory.ProductName, inventory.Size, inventory.Stock, inventory.Price, id).Error; err != nil {
		return domain.Inventories{}, err
	}

	if err := db.DB.First(&modInventory, id).Error; err != nil {
		return domain.Inventories{}, err
	}
	return modInventory, nil
}

func (i *inventoryRepository) DeleteInventory(inventoryID string) error {

	id, err := strconv.Atoi(inventoryID)
	if err != nil {
		return errors.New("converting into integet is not happened")
	}

	result := i.DB.Exec("DELETE FROM product WHERE id = ?", id)

	if result.RowsAffected < 1 {
		return errors.New("no records with that ID exist")
	}

	return nil
}

func (i *inventoryRepository) CheckInventory(pid int) (bool, error) {
	var k int
	err := i.DB.Raw("SELECT COUNT(*) FROM product WHERE id=?", pid).Scan(&k).Error
	if err != nil {
		return false, err
	}

	if k == 0 {
		return false, err
	}

	return true, err
}

func (i *inventoryRepository) CheckInventoryByCatAndName(cat int, prdct string) (bool, error) {
	var count int
	err := i.DB.Raw("select count(*) from product where product_name =? and category_id = ?", prdct, cat).Scan(&count).Error
	if err != nil {
		return false, err
	}
	if count <= 0 {
		return false, err
	}
	return true, err
}

func (i *inventoryRepository) UpdateInventory(pid int, stock int) (models.ProductsResponse, error) {

	if i.DB == nil {
		return models.ProductsResponse{}, errors.New("database connection is nil")
	}
	if err := i.DB.Exec("UPDATE product SET stock = stock + $1 WHERE id= $2", stock, pid).Error; err != nil {
		return models.ProductsResponse{}, err
	}
	var newdetails models.ProductsResponse
	var newstock int
	if err := i.DB.Raw("SELECT stock FROM product WHERE id=?", pid).Scan(&newstock).Error; err != nil {
		return models.ProductsResponse{}, err
	}
	newdetails.ID = uint(pid)
	newdetails.Stock = newstock

	return newdetails, nil

}

func (i *inventoryRepository) ShowIndividualProducts(id string) (models.ProductsResponse, error) {
	pid, error := strconv.Atoi(id)
	if error != nil {
		return models.ProductsResponse{}, errors.New("convertion not happened")
	}
	var product models.ProductsResponse
	err := i.DB.Raw(`
	SELECT
		*
		FROM
			product
		
		WHERE
			product.id = ?
			`, pid).Scan(&product).Error

	if err != nil {
		return models.ProductsResponse{}, errors.New("error retrieved record")
	}
	return product, nil

}

func (i *inventoryRepository) CheckStock(pid int) (int, error) {

	var k int
	if err := i.DB.Raw("SELECT stock FROM product WHERE id=$1", pid).Scan(&k).Error; err != nil {
		return 0, err
	}

	return k, nil
}

func (c *inventoryRepository) FetchProductDetails(productId uint) (models.Inventories, error) {
	var product models.Inventories
	err := c.DB.Raw(`SELECT * FROM product WHERE id=?`, productId).Scan(&product).Error
	return product, err
}

func (i *inventoryRepository) GetInventory(prefix string) ([]models.ProductsResponse, error) {
	var productDetails []models.ProductsResponse

	query := `
	SELECT i.*
	FROM product i
	LEFT JOIN category c ON i.category_id = c.id
	WHERE i.product_name ILIKE '%' || $1 || '%'
	OR c.category_name ILIKE '%' || $1 || '%';

`
	if err := i.DB.Raw(query, prefix).Scan(&productDetails).Error; err != nil {
		return []models.ProductsResponse{}, err
	}

	return productDetails, nil
}

func (i *inventoryRepository) FilterByCategory(CategoryIdInt int) ([]models.ProductsResponse, error) {
	var product_list []models.ProductsResponse

	query := `SELECT * FROM product WHERE category_id = ?`

	if err := i.DB.Raw(query, CategoryIdInt).Scan(&product_list).Error; err != nil {
		return nil, err
	}

	return product_list, nil
}

func (i *inventoryRepository) FilterByPrice(minPrice, maxPrice int) ([]models.ProductsResponse, error) {
    var product_list []models.ProductsResponse

    query := `SELECT * FROM product WHERE price BETWEEN ? AND ? ORDER BY price`

    if err := i.DB.Raw(query, minPrice, maxPrice).Scan(&product_list).Error; err != nil {
        return nil, fmt.Errorf("error filtering by price: %w", err)
    }

    return product_list, nil
}

func (i *inventoryRepository) FilterByPrices(minPrice, maxPrice int) ([]models.ProductsResponse, error) {
    var product_list []models.ProductsResponse

    // Use dynamic query building to handle optional parameters
    var query strings.Builder
    var args []interface{}

    query.WriteString("SELECT * FROM product WHERE 1=1")

    if minPrice > 0 {
        query.WriteString(" AND price >= ?")
        args = append(args, minPrice)
    }

    if maxPrice < 9999999 { // Only add max filter if it's not the default
        query.WriteString(" AND price <= ?")
        args = append(args, maxPrice)
    }

    query.WriteString(" ORDER BY price ASC")

    if err := i.DB.Raw(query.String(), args...).Scan(&product_list).Error; err != nil {
        return nil, fmt.Errorf("error filtering by price: %w", err)
    }

    return product_list, nil
}

// func (i *inventoryRepository) FilterByPrices(minPrice, maxPrice int) ([]models.ProductsResponse, error) {
// 	var product_list []models.ProductsResponse

// 	query := "SELECT * FROM product WHERE price BETWEEN ? AND ? ORDER BY price ASC"
	
// 	if err := i.DB.Raw(query, minPrice, maxPrice).Scan(&product_list).Error; err != nil {
// 		return nil, fmt.Errorf("error filtering products by price: %w", err)
// 	}

// 	return product_list, nil
// }