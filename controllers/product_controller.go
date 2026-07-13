package controllers

import (
	"context"
	"net/http"
	"time"

	"kiddostyle-backend/config"
	"kiddostyle-backend/models"

	fiber "github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// GetProducts returns a list of all products in the database
func GetProducts(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	productCollection := config.GetCollection(config.DB, "products")
	
	// Optional Query Filters (e.g., category, search)
	filter := bson.M{}
	category := c.Query("category")
	search := c.Query("search")

	if category != "" {
		filter["category"] = category
	}
	if search != "" {
		filter["name"] = bson.M{"$regex": search, "$options": "i"} // Case-insensitive text search
	}

	cursor, err := productCollection.Find(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch products from database",
		})
	}
	defer cursor.Close(ctx)

	var products []models.Product = make([]models.Product, 0)
	if err := cursor.All(ctx, &products); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Error processing database cursor",
		})
	}

	return c.Status(http.StatusOK).JSON(products)
}

// GetProduct returns a single product by ObjectID
func GetProduct(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	idParam := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid Product ID format",
		})
	}

	productCollection := config.GetCollection(config.DB, "products")
	var product models.Product

	err = productCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&product)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": "Product not found",
		})
	}

	return c.Status(http.StatusOK).JSON(product)
}

// CreateProduct creates and inserts a new product document
func CreateProduct(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var product models.Product
	if err := c.BodyParser(&product); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Failed to parse request body",
		})
	}

	product.ID = primitive.NewObjectID()
	product.CreatedAt = time.Now()
	product.UpdatedAt = time.Now()

	productCollection := config.GetCollection(config.DB, "products")
	_, err := productCollection.InsertOne(ctx, product)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to save product",
		})
	}

	return c.Status(http.StatusCreated).JSON(product)
}

// UpdateProduct updates product details by ID
func UpdateProduct(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	idParam := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid Product ID format",
		})
	}

	var productData map[string]interface{}
	if err := c.BodyParser(&productData); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Failed to parse request body",
		})
	}

	// Make sure we update the updated timestamp
	productData["updatedAt"] = time.Now()
	// Prevent manually modifying the ID field
	delete(productData, "id")
	delete(productData, "_id")

	update := bson.M{
		"$set": productData,
	}

	productCollection := config.GetCollection(config.DB, "products")
	result, err := productCollection.UpdateOne(ctx, bson.M{"_id": objID}, update)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to update product details",
		})
	}

	if result.MatchedCount == 0 {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": "Product not found to update",
		})
	}

	// Fetch updated product to return
	var updatedProduct models.Product
	err = productCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&updatedProduct)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Product updated, but failed to retrieve new details",
		})
	}

	return c.Status(http.StatusOK).JSON(updatedProduct)
}

// DeleteProduct deletes a product document from database
func DeleteProduct(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	idParam := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid Product ID format",
		})
	}

	productCollection := config.GetCollection(config.DB, "products")
	result, err := productCollection.DeleteOne(ctx, bson.M{"_id": objID})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to delete product from database",
		})
	}

	if result.DeletedCount == 0 {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": "Product not found to delete",
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": "Product successfully deleted",
	})
}
