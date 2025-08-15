package main

import (
	"restaurant-api/config"
	"restaurant-api/controllers"
	_ "restaurant-api/docs" // Import generated docs
	"restaurant-api/orm"
	"restaurant-api/repositories"
	"restaurant-api/routes"

	"github.com/labstack/echo/v4"
	echoSwagger "github.com/swaggo/echo-swagger"
)

// @title           Restaurant API
// @version         1.0
// @description     API for managing dishes, users, and authentication.

// @contact.name    API Support
// @contact.email   support@example.com

// @host            localhost:8080
// @BasePath        /

func main() {
	dsn := "host=localhost user=yourusername password=yourpassword dbname=restaurant port=5432 sslmode=disable TimeZone=UTC"
	orm, err := orm.NewORM(dsn)
	if err != nil {
		panic("Failed to connect to database!")
	}
	defer orm.Close()

	config.InitOAuth2()

	e := echo.New()

	// Swagger middleware
	e.GET("/swagger/*", echoSwagger.WrapHandler)

	userRepo := repositories.NewUserRepository(orm)
	authController := controllers.AuthController{UserRepo: userRepo}
	oauth2Controller := controllers.OAuth2Controller{UserRepo: userRepo}

	routes.InitRoutes(e, authController, oauth2Controller)

	e.Logger.Fatal(e.Start(":8080"))
}
