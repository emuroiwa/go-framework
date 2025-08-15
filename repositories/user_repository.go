package repositories

import (
	"restaurant-api/models"
	"restaurant-api/orm"
)

type UserRepository struct {
	orm *orm.ORM
}

func NewUserRepository(orm *orm.ORM) *UserRepository {
	return &UserRepository{orm: orm}
}

func (repo *UserRepository) CreateUser(user *models.User) error {
	// Validate the user
	if err := repo.orm.Validator.Struct(user); err != nil {
		return err
	}

	// Hash the password before saving
	hashedPassword, err := HashPassword(user.Password)
	if err != nil {
		return err
	}
	user.Password = hashedPassword

	// Save the user to the database
	return repo.orm.DB.Create(user).Error
}

func (repo *UserRepository) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	if err := repo.orm.DB.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// Additional methods for updating, deleting, etc.
