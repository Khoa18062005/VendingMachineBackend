package model

import "gorm.io/gorm"

type MachineInventory struct {
	gorm.Model
	ProductID uint    `json:"product_id" gorm:"not null"`
	Product   Product `json:"product" gorm:"foreignKey:ProductID"`
	Quantity  int     `json:"quantity" gorm:"not null;default:0"`
}
