package interfaces

import (
	"CrocsClub/pkg/domain"
	"CrocsClub/pkg/utils/models"
)

type AdminRepository interface {
	LoginHandler(adminDetails models.AdminLogin) (domain.Admin, error)
	GetUserByID(id string) (domain.Users, error)
	UpdateBlockUserByID(user domain.Users) error
	GetUsers(page int) ([]models.UserDetailsAtAdmin, error)
    NewPaymentMethod(string) error
	GetPaymentMethod() ([]models.PaymentMethodResponse, error)
	ListPaymentMethods() ([]domain.PaymentMethod, error)
	CheckIfPaymentMethodIdExists(payment string) (bool, error)
	CheckIfPaymentMethodNameExists(payment string) (bool, error)
	DeletePaymentMethod(id int) error

}
