package domain

type Category struct {
	ID           uint   `json:"id" gorm:"primaryKey"`
	CategoryName string `json:"category_name" gorm:"column:category_name"`
}

func (Category) TableName() string {
	return "Category"
}

type Inventories struct {
	ID          uint     `json:"id" gorm:"primaryKey"`
	CategoryID  uint     `json:"category_id"`
	Category    Category `json:"category" gorm:"foreignKey:CategoryID;constraint:OnDelete:CASCADE"`
	ProductName string   `json:"product_name"`
	Size        string   `json:"size" gorm:"size:W4;default:'W6';Check:size IN ('W4', 'W6', 'M6', 'W10', 'M10');"`
	Stock       int      `json:"stock"`
	Price       float64  `json:"price"`
}

