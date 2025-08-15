package controllers

import (
	"net/http"
	"restaurant-api/config"
	"restaurant-api/models"

	"github.com/labstack/echo/v4"
)

func CreateDish(c echo.Context) error {
	dish := new(models.Dish)
	if err := c.Bind(dish); err != nil {
		return err
	}

	config.DB.Create(&dish)
	return c.JSON(http.StatusCreated, dish)
}

func ListDishes(c echo.Context) error {
	var dishes []models.Dish
	config.DB.Find(&dishes)
	return c.JSON(http.StatusOK, dishes)
}

func GetDish(c echo.Context) error {
	id := c.Param("id")
	var dish models.Dish
	config.DB.First(&dish, id)
	if dish.ID == 0 {
		return echo.ErrNotFound
	}
	return c.JSON(http.StatusOK, dish)
}

func UpdateDish(c echo.Context) error {
	id := c.Param("id")
	var dish models.Dish
	config.DB.First(&dish, id)
	if dish.ID == 0 {
		return echo.ErrNotFound
	}

	if err := c.Bind(&dish); err != nil {
		return err
	}

	config.DB.Save(&dish)
	return c.JSON(http.StatusOK, dish)
}

func DeleteDish(c echo.Context) error {
	id := c.Param("id")
	var dish models.Dish
	config.DB.First(&dish, id)
	if dish.ID == 0 {
		return echo.ErrNotFound
	}

	config.DB.Delete(&dish)
	return c.NoContent(http.StatusNoContent)
}
