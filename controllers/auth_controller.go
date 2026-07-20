package controllers

import (
	"context"
	"net/http"
	"strings"
	"time"

	"kiddostyle-backend/config"
	"kiddostyle-backend/models"
	"kiddostyle-backend/utils"

	fiber "github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// RegisterAdminSeller registers Admin and Seller staff accounts
func RegisterAdminSeller(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var body struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
		Role     string `json:"role"` // "admin", "seller", "manager"
	}

	if err := c.BodyParser(&body); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Failed to parse body"})
	}

	// Normalize email: convert to lowercase and remove spaces
	normalizedEmail := strings.ToLower(strings.TrimSpace(body.Email))

	userCol := config.GetCollection(config.DB, "users")

	// Check if email already registered
	var existingUser models.User
	err := userCol.FindOne(ctx, bson.M{"email": normalizedEmail}).Decode(&existingUser)
	if err == nil {
		return c.Status(http.StatusConflict).JSON(fiber.Map{"error": "Email is already in use"})
	}

	hashedPassword, err := utils.HashPassword(body.Password)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Hashing failed"})
	}

	newUser := models.User{
		ID:         primitive.NewObjectID(),
		Name:       body.Name,
		Email:      normalizedEmail,
		Password:   hashedPassword,
		Role:       body.Role,
		Status:     "active",
		ProfilePic: "",
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	_, err = userCol.InsertOne(ctx, newUser)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to save user"})
	}

	token, _ := utils.GenerateToken(newUser.ID.Hex(), newUser.Role)

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"token": token,
		"user":  newUser,
	})
}

// LoginAdminSeller signs in staff
func LoginAdminSeller(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := c.BodyParser(&body); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Failed to parse body"})
	}

	// Normalize email input
	normalizedEmail := strings.ToLower(strings.TrimSpace(body.Email))

	userCol := config.GetCollection(config.DB, "users")
	var user models.User

	err := userCol.FindOne(ctx, bson.M{"email": normalizedEmail}).Decode(&user)
	if err != nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid email or password"})
	}

	if !utils.CheckPasswordHash(body.Password, user.Password) {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid email or password"})
	}

	if user.Status == "suspended" {
		return c.Status(http.StatusForbidden).JSON(fiber.Map{"error": "Account suspended"})
	}

	token, err := utils.GenerateToken(user.ID.Hex(), user.Role)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to generate token"})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"token": token,
		"user":  user,
	})
}

// GetUserSession returns profile session
func GetUserSession(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	userID := c.Locals("userID").(string)
	objID, _ := primitive.ObjectIDFromHex(userID)

	userCol := config.GetCollection(config.DB, "users")
	var user models.User

	err := userCol.FindOne(ctx, bson.M{"_id": objID}).Decode(&user)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "User not found"})
	}

	return c.Status(http.StatusOK).JSON(user)
}

// RegisterCustomer handles frontend website signup
func RegisterCustomer(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var body struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
		Phone    string `json:"phone"`
	}

	c.BodyParser(&body)

	// Normalize email
	normalizedEmail := strings.ToLower(strings.TrimSpace(body.Email))

	customerCol := config.GetCollection(config.DB, "customers")

	var existingCustomer models.Customer
	err := customerCol.FindOne(ctx, bson.M{"email": normalizedEmail}).Decode(&existingCustomer)
	if err == nil {
		return c.Status(http.StatusConflict).JSON(fiber.Map{"error": "Email is already registered"})
	}

	hashedPassword, _ := utils.HashPassword(body.Password)

	newCustomer := models.Customer{
		ID:         primitive.NewObjectID(),
		Name:       body.Name,
		Email:      normalizedEmail,
		Password:   hashedPassword,
		Phone:      body.Phone,
		Status:     "active",
		TotalSpent: 0,
		JoinedDate: time.Now(),
		Notes:      []string{"Registered via Storefront"},
	}

	customerCol.InsertOne(ctx, newCustomer)
	token, _ := utils.GenerateToken(newCustomer.ID.Hex(), "customer")

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"token":    token,
		"customer": newCustomer,
	})
}

// LoginCustomer handles frontend website log in
func LoginCustomer(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	c.BodyParser(&body)

	// Normalize email
	normalizedEmail := strings.ToLower(strings.TrimSpace(body.Email))

	customerCol := config.GetCollection(config.DB, "customers")
	var customer models.Customer

	err := customerCol.FindOne(ctx, bson.M{"email": normalizedEmail}).Decode(&customer)
	if err != nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid storefront credentials"})
	}

	if !utils.CheckPasswordHash(body.Password, customer.Password) {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid storefront credentials"})
	}

	token, _ := utils.GenerateToken(customer.ID.Hex(), "customer")

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"token":    token,
		"customer": customer,
	})
}

// UpdateUserProfile updates logged-in user profile & payout method
func UpdateUserProfile(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	userID := c.Locals("userID").(string)
	objID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid User ID"})
	}

	var body struct {
		Name         string              `json:"name"`
		ProfilePic   string              `json:"profilePic"`
		PayoutMethod *models.PayoutMethod `json:"payoutMethod"`
	}

	if err := c.BodyParser(&body); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Failed to parse request body"})
	}

	userCol := config.GetCollection(config.DB, "users")

	setFields := bson.M{
		"name":       body.Name,
		"profilePic": body.ProfilePic,
		"updatedAt":  time.Now(),
	}

	if body.PayoutMethod != nil {
		setFields["payoutMethod"] = body.PayoutMethod
	}

	_, err = userCol.UpdateOne(ctx, bson.M{"_id": objID}, bson.M{"$set": setFields})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update profile"})
	}

	var updatedUser models.User
	userCol.FindOne(ctx, bson.M{"_id": objID}).Decode(&updatedUser)

	return c.Status(http.StatusOK).JSON(updatedUser)
}