package repository

import (
	"CrocsClub/pkg/domain"
	"CrocsClub/pkg/repository/interfaces"
	"CrocsClub/pkg/utils/models"
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

type userDataBase struct {
	DB *gorm.DB
}

func NewUserRepository(DB *gorm.DB) interfaces.UserRepository {
	return &userDataBase{DB}
}

func (c *userDataBase) CheckUserAvailability(email string) bool {
    var count int
    // Use parameterized query to prevent SQL injection
    if err := c.DB.Raw("SELECT COUNT(*) FROM user_details WHERE email = ?", email).Scan(&count).Error; err != nil {
        fmt.Printf("CheckUserAvailability error for %s: %v\n", email, err)
        return false
    }
    fmt.Printf("CheckUserAvailability for %s: count=%d\n", email, count)
    return count > 0
}

func (c *userDataBase) UserSignUp(user models.UserDetails) (models.UserDetailsResponse, error) {
	var userDetails models.UserDetailsResponse

	// Create user record
	if err := c.DB.Create(&user).Error; err != nil {
		return models.UserDetailsResponse{}, fmt.Errorf("failed to sign up user: %w", err)
	}

	// Fetch the created user to get the ID
	if err := c.DB.Raw("SELECT id, name, email, phone FROM user_details WHERE email = ?", user.Email).Scan(&userDetails).Error; err != nil {
		return models.UserDetailsResponse{}, fmt.Errorf("failed to fetch user details: %w", err)
	}

	return userDetails, nil
}

func (cr *userDataBase) UserBlockStatus(email string) (bool, error) {
	fmt.Println(email)
	var isBlocked bool
	err := cr.DB.Raw("select blocked from user_details where email = ?", email).Scan(&isBlocked).Error
	if err != nil {
		return false, err
	}
	fmt.Println(isBlocked)
	return isBlocked, nil
}
func (c *userDataBase) FindUserByEmail(user models.UserLogin) (models.UserSignInResponse, error) {

	var user_details models.UserSignInResponse

	err := c.DB.Raw(`
		SELECT * FROM user_details where email = ? and blocked = false
		`, user.Email).Scan(&user_details).Error

	if err != nil {
		return models.UserSignInResponse{}, errors.New("error checking user details")
	}

	return user_details, nil

}

func (c *userDataBase) AddAddress(id int, address models.AddAddress, result bool) error {
	err := c.DB.Exec(`
		INSERT INTO address (user_id, name, house_name, street, city, state, phone, pin)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		id, address.Name, address.HouseName, address.Street, address.City, address.State, address.Phone, address.Pin).Error
	if err != nil {
		return fmt.Errorf("failed to add address: %w", err)
	}
	return nil
}

func (c *userDataBase) ChangePassword(id int, password string) error {
	err := c.DB.Exec("UPDATE users SET password = ? WHERE id = ?", password, id).Error
	if err != nil {
		return fmt.Errorf("failed to change password: %w", err)
	}
	return nil
}

func (c *userDataBase) CheckIfFirstAddress(id int) bool {
	var count int64
	c.DB.Model(&domain.Address{}).Where("user_id = ?", id).Count(&count)
	return count == 0
}

func (c *userDataBase) GetCartID(id int) (int, error) {
	var cartID int
	err := c.DB.Raw("SELECT id FROM carts WHERE user_id = ?", id).Scan(&cartID).Error
	return cartID, err
}

func (c *userDataBase) GetProductsInCart(cart_id int) ([]int, error) {
	var products []int
	err := c.DB.Raw("SELECT product_id FROM line_items WHERE cart_id = ?", cart_id).Scan(&products).Error
	return products, err
}

func (c *userDataBase) RemoveFromCart(cart, inventory int) error {
	return c.DB.Exec("DELETE FROM line_items WHERE cart_id = ? AND product_id = ?", cart, inventory).Error
}

func (c *userDataBase) UpdateQuantity(id, inv_id, qty int) error {
	return c.DB.Exec("UPDATE line_items SET quantity = ? WHERE cart_id = ? AND product_id = ?", qty, id, inv_id).Error
}

func (c *userDataBase) FindProductNames(inventory_id int) (string, error) {
	var name string
	err := c.DB.Raw("SELECT product_name FROM product WHERE id = ?", inventory_id).Scan(&name).Error
	return name, err
}

func (c *userDataBase) FindCartQuantity(cart_id, inventory_id int) (int, error) {
	var qty int
	err := c.DB.Raw("SELECT quantity FROM line_items WHERE cart_id = ? AND product_id = ?", cart_id, inventory_id).Scan(&qty).Error
	return qty, err
}

func (c *userDataBase) FindPrice(inventory_id int) (float64, error) {
	var price float64
	err := c.DB.Raw("SELECT price FROM product WHERE id = ?", inventory_id).Scan(&price).Error
	return price, err
}

func (c *userDataBase) FindStock(id int) (int, error) {
	var stock int
	err := c.DB.Raw("SELECT stock FROM product WHERE id = ?", id).Scan(&stock).Error
	return stock, err
}

func (c *userDataBase) FindCategory(inventory_id int) (int, error) {
	var categoryID int
	err := c.DB.Raw("SELECT category_id FROM product WHERE id = ?", inventory_id).Scan(&categoryID).Error
	return categoryID, err
}

func (c *userDataBase) GetAddress(id int) ([]domain.Address, error) {
	var addresses []domain.Address
	err := c.DB.Where("user_id = ?", id).Find(&addresses).Error
	return addresses, err
}

func (c *userDataBase) GetUserDetails(id int) (models.UserDetailsResponse, error) {
	var details models.UserDetailsResponse
	err := c.DB.Raw("SELECT id, name, email, phone FROM users WHERE id = ?", id).Scan(&details).Error
	return details, err
}

func (c *userDataBase) Edit(id int, user models.Edit) (models.Edit, error) {
	err := c.DB.Exec("UPDATE users SET name = ?, email = ?, phone = ? WHERE id = ?", user.Name, user.Email, user.Phone, id).Error
	return user, err
}

func (c *userDataBase) GetPassword(id int) (string, error) {
	var password string
	err := c.DB.Raw("SELECT password FROM users WHERE id = ?", id).Scan(&password).Error
	return password, err
}

func (c *userDataBase) FindWishlistItem(ctx context.Context, productID, userID uint) (domain.Wishlist, error) {
	var wishList domain.Wishlist
	query := `SELECT * FROM wish_lists WHERE user_id=? AND product_id=?`
	if c.DB.Raw(query, userID, productID).Scan(&wishList).Error != nil {
		return wishList, errors.New("failed to find wishlist item")
	}
	return wishList, nil
}
