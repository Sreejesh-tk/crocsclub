package models

type UserDetails struct {
	Id              uint   `gorm:"primaryKey;autoIncrement"`
	Name            string `gorm:"not null" json:"name"`
	Email           string `gorm:"unique;not null" json:"email"`
	Password        string `gorm:"not null" json:"password"`
	ConfirmPassword string `json:"confirmPassword" gorm:"-"`
	Phone           string `gorm:"not null" json:"mobile"`
	Blocked         bool   `gorm:"default:false"`
	IsAdmin         bool   `gorm:"column:isadmin;default:false"`
}

type Address struct {
	Id        uint   `json:"id" gorm:"unique;not null"`
	UserID    uint   `json:"user_id"`
	Name      string `json:"name" validate:"required"`
	HouseName string `json:"house_name" validate:"required"`
	Street    string `json:"street" validate:"required"`
	City      string `json:"city" validate:"required"`
	State     string `json:"state" validate:"required"`
	Phone     string `json:"phone" validate:"required"`
	Pin       string `json:"pin" validate:"required"`
}

type AddAddress struct {
	Name      string `json:"name" validate:"required"`
	HouseName string `json:"house_name" validate:"required"`
	Street    string `json:"street" validate:"required"`
	City      string `json:"city" validate:"required"`
	State     string `json:"state" validate:"required"`
	Phone     string `json:"phone" validate:"required"`
	Pin       string `json:"pin" validate:"required"`
}

type TokenUsers struct {
	Users UserDetailsResponse
	Token string
}

type UserDetailsResponse struct {
	Id    uint   `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}

type UserLogin struct {
    Email    string `json:"email" form:"email" binding:"required"`
    Password string `json:"password" form:"password" binding:"required"`
}

type UserSignInResponse struct {
	Id       uint   `json:"id"`
	UserID   uint   `json:"user_id"`
	Name     string `json:"name" validate:"required"`
	Email    string `json:"email" validate:"required,email"`
	Phone    string `json:"phone" validate:"required"`
	Password string `json:"password" validate:"required"`
}

type UserDetailsAtAdmin struct {
	Id          int    `json:"id"`
	Name        string `json:"name"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	BlockStatus bool   `json:"block_status"`
}

type GetCart struct {
	ID          int     `json:"product_id"`
	ProductName string  `json:"product_name"`
	Category_id int     `json:"category_id"`
	Quantity    int     `json:"quantity"`
	Price       int     `json:"price"`
	Total       float64 `json:"total_price"`
}

type GetCartResponse struct {
	ID   int
	Data []GetCart
}

type CheckOut struct {
	CartID        int
	Addresses     []Address
	Products      []GetCart
	PaymentMethod []PaymentMethodResponse
}

type Edit struct {
	Name  string `json:"name" validate:"required"`
	Email string `json:"email" validate:"required,email"`
	Phone string `json:"phone" validate:"required"`
}

type ChangePassword struct {
	Oldpassword string `json:"old_password" validate:"required"`
	Password    string `json:"password" validate:"required,min=6"`
	Repassword  string `json:"resetted_password" validate:"required,eqfield=Password"`
}
