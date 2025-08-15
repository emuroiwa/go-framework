package controllers

import (
	"context"
	"encoding/json"
	"net/http"
	"restaurant-api/config"
	"restaurant-api/models"
	"restaurant-api/repositories"
	"time"

	"github.com/dgrijalva/jwt-go"
	"github.com/labstack/echo/v4"
	"golang.org/x/oauth2"
)

type OAuth2Controller struct {
	UserRepo *repositories.UserRepository
}

// Step 1: Redirect user to Google's OAuth 2.0 consent page
func (ctrl *OAuth2Controller) GoogleLogin(c echo.Context) error {
	url := config.GoogleOauthConfig.AuthCodeURL("state-token", oauth2.AccessTypeOffline)
	return c.Redirect(http.StatusTemporaryRedirect, url)
}

// Step 2: Handle callback from Google
func (ctrl *OAuth2Controller) GoogleCallback(c echo.Context) error {
	state := c.QueryParam("state")
	if state != "state-token" {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "invalid state"})
	}

	code := c.QueryParam("code")
	token, err := config.GoogleOauthConfig.Exchange(context.Background(), code)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "failed to exchange token"})
	}

	// Fetch user information
	client := config.GoogleOauthConfig.Client(context.Background(), token)
	userInfoResponse, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "failed to get user info"})
	}
	defer userInfoResponse.Body.Close()

	userInfo := struct {
		Email    string `json:"email"`
		Name     string `json:"name"`
		Picture  string `json:"picture"`
		GoogleID string `json:"id"`
	}{}
	if err := json.NewDecoder(userInfoResponse.Body).Decode(&userInfo); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "failed to decode user info"})
	}

	// Check if user exists in DB; if not, create a new one
	user, err := ctrl.UserRepo.GetUserByEmail(userInfo.Email)
	if err != nil {
		newUser := &models.User{
			Name:  userInfo.Name,
			Email: userInfo.Email,
			// Leave password empty since it's an OAuth user
			// Add other fields like GoogleID if required
		}
		if err := ctrl.UserRepo.CreateUser(newUser); err != nil {
			return c.JSON(http.StatusInternalServerError, echo.Map{"error": "failed to create user"})
		}
		user = newUser
	}

	// Generate JWT token
	tokenString := GenerateJWTToken(user.ID)
	return c.JSON(http.StatusOK, echo.Map{"token": tokenString})
}

// Utility function to generate JWT token
func GenerateJWTToken(userID uint) string {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(time.Hour * 72).Unix(),
	})
	tokenString, _ := token.SignedString([]byte("secret"))
	return tokenString
}
