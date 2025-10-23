package domain

import "time"

type Order struct {
	ID        uint      `json:"id"`
	UserID    uint      `json:"user_id"`
	Status    string    `json:"status" gorm:"default:pending"`
	CreatedAt time.Time `json:"created_at"`
	Items     []OrderItem
}

type OrderItem struct {
	ID       uint `json:"id"`
	OrderID  uint `json:"order_id"`
	MenuID   uint `json:"menu_id"`
	Quantity int  `json:"quantity"`
	Menu     Menu `json:"menu" gorm:"foreignKey:MenuID"`
}
