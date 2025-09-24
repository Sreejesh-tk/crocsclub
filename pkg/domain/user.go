package domain

type Users struct {
	ID       uint   `json:"id" gorm:"primaryKey;autoIncrement;unique;not null"`
	Name     string `json:"name"`
	Email    string `json:"email" gorm:"unique" validate:"email"`
	Password string `json:"password" validate:"min=8,max=20"`
	Phone    string `json:"phone"`
	Blocked  bool   `json:"blocked" gorm:"default:false"`
	Isadmin  bool   `json:"isadmin" gorm:"default:false;check:isadmin IN (true, false)"`
}

func (Users) TableName() string {
	return "user_details"
}

type Address struct {
	Id        uint   `json:"id" gorm:"unique;not null"`
	UserID    uint   `json:"user_id"`
	Users     Users  `json:"-" gorm:"foreignkey:UserID"`
	Name      string `json:"name" validate:"required"`
	HouseName string `json:"house_name" validate:"required"`
	Street    string `json:"street" validate:"required"`
	City      string `json:"city" validate:"required"`
	State     string `json:"state" validate:"required"`
	Phone     string `json:"phone" validate:"required"`
	Pin       string `json:"pin" validate:"required"`
	Default   bool   `json:"default" validate:"required"`
}

func (Address) TableName() string {
	return "address_details"
}
