package controllers

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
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

// UploadBase64ToS3 decodes a Base64 image payload and uploads it directly to AWS S3
func UploadBase64ToS3(base64Str string, filename string) (string, error) {
	// If base64 has header data:image/png;base64, strip it
	parts := strings.Split(base64Str, ";base64,")
	actualBase64 := base64Str
	contentType := "image/png" // default content type

	if len(parts) == 2 {
		actualBase64 = parts[1]
		headerParts := strings.Split(parts[0], "data:")
		if len(headerParts) == 2 {
			contentType = headerParts[1]
		}
	}

	// Decode bytes
	decodedBytes, err := base64.StdEncoding.DecodeString(actualBase64)
	if err != nil {
		return "", fmt.Errorf("failed to decode base64 payload: %w", err)
	}

	fileReader := bytes.NewReader(decodedBytes)

	// Upload to S3
	return utils.UploadToS3(filename, fileReader, contentType)
}

func GetCustomers(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	customerCollection := config.GetCollection(config.DB, "customers")
	cursor, err := customerCollection.Find(ctx, bson.M{})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	defer cursor.Close(ctx)

	var customers []models.Customer = make([]models.Customer, 0)
	cursor.All(ctx, &customers)
	return c.Status(http.StatusOK).JSON(customers)
}

func CreateCustomer(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var customer models.Customer
	c.BodyParser(&customer)

	customer.ID = primitive.NewObjectID()
	customer.JoinedDate = time.Now()

	customerCollection := config.GetCollection(config.DB, "customers")
	customerCollection.InsertOne(ctx, customer)
	return c.Status(http.StatusCreated).JSON(customer)
}

func UpdateCustomer(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	id := c.Params("id")
	objID, _ := primitive.ObjectIDFromHex(id)

	var updateData map[string]interface{}
	c.BodyParser(&updateData)

	customerCollection := config.GetCollection(config.DB, "customers")
	customerCollection.UpdateOne(ctx, bson.M{"_id": objID}, bson.M{"$set": updateData})
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Customer updated"})
}

func DeleteCustomer(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	id := c.Params("id")
	objID, _ := primitive.ObjectIDFromHex(id)

	customerCollection := config.GetCollection(config.DB, "customers")
	customerCollection.DeleteOne(ctx, bson.M{"_id": objID})
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Customer profile deleted"})
}

// GetCustomerTrailImages returns the logged-in customer's fitting images
func GetCustomerTrailImages(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	customerID := c.Locals("userID").(string)
	objID, _ := primitive.ObjectIDFromHex(customerID)

	customerCol := config.GetCollection(config.DB, "customers")
	var customer models.Customer

	err := customerCol.FindOne(ctx, bson.M{"_id": objID}).Decode(&customer)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Customer not found"})
	}

	if customer.TrailImages == nil {
		customer.TrailImages = make(map[string]string)
	}

	return c.Status(http.StatusOK).JSON(customer.TrailImages)
}

// UpdateCustomerTrailImage saves/re-uploads a fitting image for a specific slot (converts Base64 payload to S3 URL)
func UpdateCustomerTrailImage(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	customerID := c.Locals("userID").(string)
	objID, _ := primitive.ObjectIDFromHex(customerID)

	var body struct {
		Slot  string `json:"slot"`  // e.g. "Front", "Back"
		Image string `json:"image"` // Base64 string
	}

	if err := c.BodyParser(&body); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid body"})
	}

	if body.Slot == "" || body.Image == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Slot and Image fields are required"})
	}

	// Construct unique S3 file key
	uniqueFilename := fmt.Sprintf("trail_images/%s_%s_%d.png", customerID, body.Slot, time.Now().Unix())

	// Try uploading Base64 to S3, fallback to raw Base64 string in DB if S3 is offline/disabled
	savedValue := body.Image
	s3URL, err := UploadBase64ToS3(body.Image, uniqueFilename)
	if err == nil {
		savedValue = s3URL
		fmt.Printf("Successfully uploaded trail image for slot %s to S3: %s\n", body.Slot, s3URL)
	} else {
		fmt.Printf("Warning: S3 trail upload failed, falling back to local MongoDB storage: %v\n", err)
	}

	customerCol := config.GetCollection(config.DB, "customers")
	updateField := "trailImages." + body.Slot

	_, err = customerCol.UpdateOne(ctx, bson.M{"_id": objID}, bson.M{"$set": bson.M{updateField: savedValue}})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update fitting database records"})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": "Fitting image updated successfully",
		"slot":    body.Slot,
		"url":     savedValue,
	})
}

// DeleteCustomerTrailImage deletes a fitting image slot
func DeleteCustomerTrailImage(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	customerID := c.Locals("userID").(string)
	objID, _ := primitive.ObjectIDFromHex(customerID)

	slot := c.Params("slot")

	customerCol := config.GetCollection(config.DB, "customers")

	updateField := "trailImages." + slot
	_, err := customerCol.UpdateOne(ctx, bson.M{"_id": objID}, bson.M{"$unset": bson.M{updateField: ""}})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to delete image"})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Fitting image deleted", "slot": slot})
}