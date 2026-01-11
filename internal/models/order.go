package models

import (
	"gorm.io/gorm"
)

type Order struct {
	gorm.Model
	UserID uint        `json:"user_id"`
	User   User        `json:"user" gorm:"foreignKey:UserID"`
	Items  []OrderItem `json:"items" gorm:"foreignKey:OrderID"`
	Total  float64     `json:"total"`
	Status string      `json:"status" gorm:"default:'pending'"` // pending, paid, shipped, cancelled
}

type OrderItem struct {
	gorm.Model
	OrderID   uint    `json:"order_id"`
	ProductID uint    `json:"product_id"`
	Product   Product `json:"product" gorm:"foreignKey:ProductID"`
	Quantity  int     `json:"quantity"`
	Price     float64 `json:"price"` // Snapshot of price at time of order
}
