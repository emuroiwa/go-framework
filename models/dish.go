package models

import "github.com/jinzhu/gorm"

type Dish struct {
	gorm.Model
	Name         string  `json:"name" validate:"required"`
	Description  string  `json:"description"`
	Price        float64 `json:"price" validate:"required"`
	Image        string  `json:"image"`
	RestaurantID uint    `json:"restaurant_id"`
}
