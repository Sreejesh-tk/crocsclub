package domain

// import "gorm.io/gorm"
import "time"

type PaymentMethod struct {
	ID           uint   `gorm:"primarykey"`
	Payment_Name string `json:"payment_name"`
	IsDeleted    bool   `json:"is_deleted" gorm:"default:false"`
}

type OrderResponse struct {
	UserID          uint          `json:"user_id" gorm:"not null"`
	Users           Users         `json:"-" gorm:"foreignkey:UserID"`
	AddressID       uint          `json:"address_id" gorm:"not null"`
	Address         Address       `json:"-" gorm:"foreignkey:AddressID"`
	PaymentMethodID uint          `json:"paymentmethod_id"`
	PaymentMethod   PaymentMethod `json:"-" gorm:"foreignkey:PaymentMethodID"`
	FinalPrice      float64       `json:"price"`
	OrderStatus     string        `json:"order_status" gorm:"order_status:4;default:'PENDING';check:order_status IN ('PENDING', 'SHIPPED','DELIVERED','CANCELED','RETURNED')"`
	PaymentStatus   string        `json:"payment_status" gorm:"payment_status:2;default:'NOT PAID';check:payment_status IN ('PAID', 'NOT PAID')"`
}

// Order represents the order header
type Order struct {
    ID              int       `json:"id"`
    UserID          int       `json:"user_id"`
    AddressID       int       `json:"address_id"`
    PaymentMethodID int       `json:"payment_method_id"`
	FinalPrice      float64   `gorm:"type:decimal(10,2);not null"`
    OrderStatus     string    `json:"order_status"`
    PaymentStatus   string    `json:"payment_status"`
    CreatedAt       time.Time `json:"created_at"`
}

// OrderItem represents individual products in an order
type OrderItem struct {
    ID         int     `json:"id"`
    OrderID    int     `json:"order_id"`
    ProductID  int     `json:"product_id"`
    Quantity   int     `json:"quantity"`
    TotalPrice float64 `json:"total_price"`
    CreatedAt  time.Time `json:"created_at"`
}

type CombinedOrderDetails struct {
	OrderId       string  `json:"order_id"`
	Amount        float64 `json:"amount"`
	OrderStatus   string  `json:"order_status"`
	PaymentStatus bool    `json:"payment_status"`
	Name          string  `json:"name"`
	Email         string  `json:"email"`
	Phone         string  `json:"phone"`
	HouseName     string  `json:"house_name" validate:"required"`
	State         string  `json:"state" validate:"required"`
	Pin           string  `json:"pin" validate:"required"`
	Street        string  `json:"street"`
	City          string  `json:"city"`
}

type OrderDetails struct {
	ID            int     `json:"id" gorm:"id"`
	Username      string  `json:"name"`
	Address       string  `json:"address"`
	PaymentMethod string  `json:"payment_method" gorm:"payment_method"`
	Total         float64 `json:"total"`
}

type AdminOrdersResponse struct {
	Pending   []OrderDetails
	Shipped   []OrderDetails
	Delivered []OrderDetails
	Canceled  []OrderDetails
	Returned  []OrderDetails
}