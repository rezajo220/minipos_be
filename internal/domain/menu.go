package domain

type Menu struct {
	ID          uint    `json:"id" gorm:"primaryKey"`
	Name        string  `json:"name" gorm:"not null"`
	Description string  `json:"description"`
	Price       float64 `json:"price" gorm:"not null"`
	BOM         []BOM   `json:"bom,omitempty" gorm:"foreignKey:MenuID"`
}

type BOM struct {
	ID         uint     `json:"id" gorm:"primaryKey"`
	MenuID     uint     `json:"menu_id"`
	MaterialID uint     `json:"material_id"`
	Quantity   float64  `json:"quantity" gorm:"not null"`
	Material   Material `json:"material" gorm:"foreignKey:MaterialID"`
}
