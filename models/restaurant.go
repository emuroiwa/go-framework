package models

import "github.com/jinzhu/gorm"

type Restaurant struct {
	gorm.Model
	Name   string `json:"name" validate:"required"`
	Dishes []Dish `gorm:"foreignkey:RestaurantID"`
}
