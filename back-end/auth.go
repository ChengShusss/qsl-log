package main

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/chengshusss/sql-log/back-end/db"
	"github.com/chengshusss/sql-log/back-end/model"
)

// JWT Secret (should be set in environment variable for production)
var jwtSecret = []byte("qsl-log-secret-key")

// HashPassword hashes a password using bcrypt
func HashPassword(password string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hashed), err
}

// ComparePasswords compares a hashed password with a plaintext password
func ComparePasswords(hashedPassword, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}

// CreateToken creates a JWT access token for a user
func CreateAccessToken(userID uint) (string, error) {
	// Create claims with short expiration (15 minutes for access token)
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(time.Minute * 15).Unix(), // Expires in 15 minutes
		"iat":     time.Now().Unix(),
	}

	// Create token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Sign and get the complete encoded token as a string
	return token.SignedString(jwtSecret)
}

// CreateRefreshToken creates a JWT refresh token for a user
// Stores the refresh token in the database (one-to-one relationship)
func CreateRefreshToken(userID uint) (string, error) {
	// Create claims with long expiration (7 days for refresh token)
	expiresAt := time.Now().Add(time.Hour * 24 * 7)
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     expiresAt.Unix(), // Expires in 7 days
		"iat":     time.Now().Unix(),
	}

	// Create and sign token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		return "", err
	}

	// Delete any existing refresh token for this user
	if err := db.GetDB().Where("user_id = ?", userID).Delete(&model.RefreshToken{}).Error; err != nil {
		return "", err
	}

	// Create new refresh token record
	refreshToken := model.RefreshToken{
		UserID:    userID,
		Token:     tokenString,
		ExpiresAt: expiresAt,
	}

	// Save to database
	if err := db.GetDB().Create(&refreshToken).Error; err != nil {
		return "", err
	}

	return tokenString, nil
}

// Register handles user registration
func Register(c *fiber.Ctx) error {
	// Request body structure
	type RegisterRequest struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	// Parse request body
	var req RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	// Check if user already exists
	var existingUser model.User
	if err := db.GetDB().Where("username = ?", req.Username).First(&existingUser).Error; err == nil {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "Username already exists"})
	}

	// Hash the password
	hashedPassword, err := HashPassword(req.Password)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to hash password"})
	}

	// Create new user
	user := model.User{
		Username: req.Username,
		Password: hashedPassword,
	}

	if err := db.GetDB().Create(&user).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create user"})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"message": "User registered successfully"})
}

// Login handles user login
func Login(c *fiber.Ctx) error {
	// Request body structure
	type LoginRequest struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	// Parse request body
	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	// Find user
	var user model.User
	if err := db.GetDB().Where("username = ?", req.Username).First(&user).Error; err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid username or password"})
	}

	// Check password
	if err := ComparePasswords(user.Password, req.Password); err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid username or password"})
	}

	// Create JWT tokens
	accessToken, err := CreateAccessToken(user.ID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to generate access token"})
	}

	refreshToken, err := CreateRefreshToken(user.ID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to generate refresh token"})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message":            "Login successful",
		"user_id":            user.ID,
		"access_token":       accessToken,
		"refresh_token":      refreshToken,
		"access_expires_in":  time.Minute * 15,
		"refresh_expires_in": time.Hour * 24 * 7,
	})
}

// RefreshToken handles JWT token refresh
func RefreshToken(c *fiber.Ctx) error {
	// Request body structure
	type RefreshRequest struct {
		RefreshToken string `json:"refresh_token"`
	}

	// Parse request body
	var req RefreshRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	refreshTokenString := req.RefreshToken

	// First, check if refresh token exists in database
	var storedToken model.RefreshToken
	if err := db.GetDB().Where("token = ?", refreshTokenString).First(&storedToken).Error; err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid or expired refresh token"})
	}

	// Check if token is expired
	if storedToken.ExpiresAt.Before(time.Now()) {
		// Delete expired token from database
		db.GetDB().Delete(&storedToken)
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Refresh token has expired"})
	}

	// Parse token to validate its structure and claims
	token, err := jwt.Parse(refreshTokenString, func(token *jwt.Token) (interface{}, error) {
		// Make sure the signing method is correct
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fiber.NewError(fiber.StatusUnauthorized, "Invalid token signing method")
		}
		return jwtSecret, nil
	})

	if err != nil {
		// Delete invalid token from database
		db.GetDB().Delete(&storedToken)
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid refresh token"})
	}

	// Validate token claims
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		// Get user ID from claims (should match storedToken.UserID for security)
		claimUserID := uint(claims["user_id"].(float64))
		if claimUserID != storedToken.UserID {
			// Delete tampered token from database
			db.GetDB().Delete(&storedToken)
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid refresh token claims"})
		}

		// Create new tokens - CreateRefreshToken will delete old refresh token
		accessToken, err := CreateAccessToken(storedToken.UserID)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to generate access token"})
		}

		// Create new refresh token (token rotation)
		newRefreshToken, err := CreateRefreshToken(storedToken.UserID)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to generate refresh token"})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"message":            "Token refreshed successfully",
			"access_token":       accessToken,
			"refresh_token":      newRefreshToken,
			"access_expires_in":  time.Minute * 15,
			"refresh_expires_in": time.Hour * 24 * 7,
		})
	}

	// Delete invalid token from database
	db.GetDB().Delete(&storedToken)
	return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid refresh token claims"})
}

// AuthMiddleware checks if user is authenticated using JWT
func AuthMiddleware(c *fiber.Ctx) error {
	// Get token from Authorization header
	tokenString := c.Get("Authorization")
	if tokenString == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Missing authorization token"})
	}

	// Remove "Bearer " prefix if present
	if len(tokenString) > 7 && tokenString[:7] == "Bearer " {
		tokenString = tokenString[7:]
	}

	// Parse token
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Make sure the signing method is correct
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fiber.NewError(fiber.StatusUnauthorized, "Invalid token signing method")
		}
		return jwtSecret, nil
	})

	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid or expired token"})
	}

	// Validate token claims
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		// Get user ID from claims
		userID := uint(claims["user_id"].(float64))
		// Set user ID in context locals
		c.Locals("user_id", userID)
		return c.Next()
	}

	return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid token claims"})
}
