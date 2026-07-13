package controllers

import (
	"fmt"
	"net/http"
	"path/filepath"
	"time"

	"kiddostyle-backend/utils"

	fiber "github.com/gofiber/fiber/v2"
)

// UploadImage handles parsing image files and uploading them to AWS S3 (folder-wise)
func UploadImage(c *fiber.Ctx) error {
	// Parse folder path parameter (e.g. "profiles", "products", "categories")
	folder := c.FormValue("folder")
	if folder == "" {
		folder = "general"
	}

	// Parse the form file
	fileHeader, err := c.FormFile("image")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "No image file uploaded in 'image' field",
		})
	}

	// Validate file size (limit to 10 MB)
	if fileHeader.Size > 10*1024*1024 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Image size exceeds 10MB limit",
		})
	}

	// Validate content type
	contentType := fileHeader.Header.Get("Content-Type")
	if contentType != "image/jpeg" && contentType != "image/png" && contentType != "image/webp" && contentType != "image/jpg" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Only JPEG, PNG, and WEBP image types are allowed",
		})
	}

	// Open the file
	file, err := fileHeader.Open()
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to open uploaded file",
		})
	}
	defer file.Close()

	// Generate a unique filename using timestamp
	ext := filepath.Ext(fileHeader.Filename)
	uniqueFilename := fmt.Sprintf("%s/%d%s", folder, time.Now().UnixNano(), ext)

	// Upload to S3
	imageURL, err := utils.UploadToS3(uniqueFilename, file, contentType)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Failed to upload image to S3: %v", err),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"url":      imageURL,
		"filename": uniqueFilename,
	})
}

// UpdateImage handles uploading a new image while deleting the old image key
func UpdateImage(c *fiber.Ctx) error {
	// 1. Upload new image
	fileHeader, err := c.FormFile("image")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "No new image uploaded"})
	}

	oldKey := c.FormValue("oldKey")
	folder := c.FormValue("folder")
	if folder == "" {
		folder = "general"
	}

	file, err := fileHeader.Open()
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to open file"})
	}
	defer file.Close()

	contentType := fileHeader.Header.Get("Content-Type")
	ext := filepath.Ext(fileHeader.Filename)
	uniqueFilename := fmt.Sprintf("%s/%d%s", folder, time.Now().UnixNano(), ext)

	imageURL, err := utils.UploadToS3(uniqueFilename, file, contentType)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	// 2. Delete old image from S3 if key was provided
	if oldKey != "" {
		_ = utils.DeleteFromS3(oldKey)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"url":      imageURL,
		"filename": uniqueFilename,
	})
}

// DeleteImage deletes a file key from the configured S3 bucket
func DeleteImage(c *fiber.Ctx) error {
	var body struct {
		Key string `json:"key"` // e.g. "products/123456789.png"
	}

	if err := c.BodyParser(&body); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if body.Key == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "File key is required"})
	}

	err := utils.DeleteFromS3(body.Key)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Failed to delete file from S3: %v", err),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": "File deleted successfully from S3",
	})
}
