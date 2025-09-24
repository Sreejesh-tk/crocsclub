package repository

import (
	"CrocsClub/pkg/domain"
	interfaces "CrocsClub/pkg/repository/interfaces"
	"CrocsClub/pkg/utils/models"
	"errors"
	"fmt"
	"strconv"

	"gorm.io/gorm"
)

type adminRepository struct {
	DB *gorm.DB
}

func NewAdminRepository(DB *gorm.DB) interfaces.AdminRepository {
	return &adminRepository{
		DB: DB,
	}
}

func (ad *adminRepository) LoginHandler(adminDetails models.AdminLogin) (domain.Admin, error) {

	var adminCompareDetails domain.Admin
	if err := ad.DB.Raw("select * from admins where username = ? ", adminDetails.Email).Scan(&adminCompareDetails).Error; err != nil {
		return domain.Admin{}, err
	}
	// DEBUG: Print the password fetched from the database
	fmt.Println("[DEBUG] Admin password from DB:", adminCompareDetails.Password, "(len:", len(adminCompareDetails.Password), ")")
	return adminCompareDetails, nil
}

func (ad *adminRepository) GetUserByID(id string) (domain.Users, error) {

	user_id, err := strconv.Atoi(id)
	if err != nil {
		return domain.Users{}, err
	}

	var count int
	if err := ad.DB.Raw("select count(*) from user_details where id = ?", user_id).Scan(&count).Error; err != nil {
		return domain.Users{}, err
	}
	if count < 1 {
		return domain.Users{}, errors.New("user for the given id does not exist")
	}

	query := fmt.Sprintf("select * from user_details where id = '%d'", user_id)
	var userDetails domain.Users

	if err := ad.DB.Raw(query).Scan(&userDetails).Error; err != nil {
		return domain.Users{}, err
	}

	return userDetails, nil
}
func (ad *adminRepository) UpdateBlockUserByID(user domain.Users) error {

	err := ad.DB.Exec("update users set blocked = ? where id = ?", user.Blocked, user.ID).Error
	if err != nil {
		return err
	}

	return nil

}
func (ad *adminRepository) GetUsers(page int) ([]models.UserDetailsAtAdmin, error) {
	// pagination purpose -
	if page == 0 {
		page = 1
	}
	offset := (page - 1) * 2
	var userDetails []models.UserDetailsAtAdmin

	if err := ad.DB.Raw("select id,name,email,phone,blocked from users limit ? offset ?", 20, offset).Scan(&userDetails).Error; err != nil {
		return []models.UserDetailsAtAdmin{}, err
	}

	return userDetails, nil

}

func (i *adminRepository) NewPaymentMethod(pay string) error {
	if pay == "" {
		return errors.New("cannot enter empty values")
	}

	if err := i.DB.Exec("insert into payment_method(payment_name)values($1)", pay).Error; err != nil {
		return err
	}

	return nil

}

func (a *adminRepository) GetPaymentMethod() ([]models.PaymentMethodResponse, error) {
	var model []models.PaymentMethodResponse
	err := a.DB.Raw("SELECT * FROM payment_method where is_deleted = 'false'").Scan(&model).Error
	if err != nil {
		return []models.PaymentMethodResponse{}, err
	}

	return model, nil
}

func (a *adminRepository) ListPaymentMethods() ([]domain.PaymentMethod, error) {
	var model []domain.PaymentMethod
	err := a.DB.Raw("SELECT * FROM payment_method where is_deleted = false").Scan(&model).Error
	if err != nil {
		return []domain.PaymentMethod{}, err
	}

	return model, nil
}

func (a *adminRepository) CheckIfPaymentMethodIdExists(payment string) (bool, error) {
	var count int64
	err := a.DB.Raw("SELECT COUNT(*) FROM payment_method WHERE id = $1 and is_deleted = false", payment).Scan(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (a *adminRepository) CheckIfPaymentMethodNameExists(payment string) (bool, error) {
	var count int64
	err := a.DB.Raw("SELECT COUNT(*) FROM payment_method WHERE payment_name = $1 and is_deleted = false", payment).Scan(&count).Error
	if err != nil {
		return false, err
	}

	return count > 0, nil
}
func (a *adminRepository) DeletePaymentMethod(id int) error {

	err := a.DB.Exec("UPDATE payment_method SET is_deleted = true WHERE id = $1 ", id).Error
	if err != nil {
		return err
	}

	return nil
}

