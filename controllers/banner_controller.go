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

func GetBanners(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	bannerCollection := config.GetCollection(config.DB, "banners")
	cursor, err := bannerCollection.Find(ctx, bson.M{})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	defer cursor.Close(ctx)

	var banners []models.Banner = make([]models.Banner, 0)
	cursor.All(ctx, &banners)
	return c.Status(http.StatusOK).JSON(banners)
}

func CreateBanner(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var banner models.Banner
	c.BodyParser(&banner)

	banner.ID = primitive.NewObjectID()
	banner.CreatedAt = time.Now()

	bannerCollection := config.GetCollection(config.DB, "banners")
	bannerCollection.InsertOne(ctx, banner)
	return c.Status(http.StatusCreated).JSON(banner)
}

func UpdateBanner(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	id := c.Params("id")
	objID, _ := primitive.ObjectIDFromHex(id)

	var updateData map[string]interface{}
	c.BodyParser(&updateData)

	bannerCollection := config.GetCollection(config.DB, "banners")
	bannerCollection.UpdateOne(ctx, bson.M{"_id": objID}, bson.M{"$set": updateData})
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Banner updated"})
}

func DeleteBanner(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	id := c.Params("id")
	objID, _ := primitive.ObjectIDFromHex(id)

	bannerCollection := config.GetCollection(config.DB, "banners")
	bannerCollection.DeleteOne(ctx, bson.M{"_id": objID})
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Banner deleted"})
}