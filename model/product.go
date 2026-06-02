package model

import "gorm.io/gorm"

type Product struct {
	gorm.Model
	Name     string `json:"name" gorm:"type:varchar(100);not null"`
	Price    int    `json:"price" gorm:"not null"`
	ImageURL string `json:"image_url" gorm:"type:varchar(500);nullable"`
}
