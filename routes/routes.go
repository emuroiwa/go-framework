package routes

import (
	"restaurant-api/controllers"
	"restaurant-api/middlewares"

	"github.com/labstack/echo/v4"
)

func InitRoutes(e *echo.Echo, authController controllers.AuthController, oauth2Controller controllers.OAuth2Controller) {
	e.POST("/register", controllers.Register)
	e.POST("/login", controllers.Login)

	// OAuth2 routes
	e.GET("/auth/google/login", oauth2Controller.GoogleLogin)
	e.GET("/auth/google/callback", oauth2Controller.GoogleCallback)

	r := e.Group("/api")
	r.Use(middlewares.JWTMiddleware())

	r.POST("/dishes", controllers.CreateDish)
	r.GET("/dishes", controllers.ListDishes)
	r.GET("/dishes/:id", controllers.GetDish)
	r.PUT("/dishes/:id", controllers.UpdateDish)
	r.DELETE("/dishes/:id", controllers.DeleteDish)
}
