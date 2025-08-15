package repositories

import (
	"restaurant-api/models"
	"restaurant-api/orm"
)

type DishRepository struct {
	orm *orm.ORM
}

func NewDishRepository(orm *orm.ORM) *DishRepository {
	return &DishRepository{orm: orm}
}

func (repo *DishRepository) CreateDish(dish *models.Dish) error {
	// Validate the dish
	if err := repo.orm.Validator.Struct(dish); err != nil {
		return err
	}

	// Save the dish to the database
	return repo.orm.DB.Create(dish).Error
}

func (repo *DishRepository) GetDishByID(id uint) (*models.Dish, error) {
	var dish models.Dish
	if err := repo.orm.DB.First(&dish, id).Error; err != nil {
		return nil, err
	}
	return &dish, nil
}

// Additional methods for updating, deleting, etc.
