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

func GetBrands(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	brandCollection := config.GetCollection(config.DB, "brands")
	cursor, err := brandCollection.Find(ctx, bson.M{})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	defer cursor.Close(ctx)

	var brands []models.Brand = make([]models.Brand, 0)
	cursor.All(ctx, &brands)
	return c.Status(http.StatusOK).JSON(brands)
}

func CreateBrand(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var brand models.Brand
	c.BodyParser(&brand)

	brand.ID = primitive.NewObjectID()
	brand.CreatedAt = time.Now()

	brandCollection := config.GetCollection(config.DB, "brands")
	brandCollection.InsertOne(ctx, brand)
	return c.Status(http.StatusCreated).JSON(brand)
}

func UpdateBrand(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	id := c.Params("id")
	objID, _ := primitive.ObjectIDFromHex(id)

	var updateData map[string]interface{}
	c.BodyParser(&updateData)

	brandCollection := config.GetCollection(config.DB, "brands")
	brandCollection.UpdateOne(ctx, bson.M{"_id": objID}, bson.M{"$set": updateData})
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Brand updated"})
}

func DeleteBrand(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	id := c.Params("id")
	objID, _ := primitive.ObjectIDFromHex(id)

	brandCollection := config.GetCollection(config.DB, "brands")
	brandCollection.DeleteOne(ctx, bson.M{"_id": objID})
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Brand deleted"})
}