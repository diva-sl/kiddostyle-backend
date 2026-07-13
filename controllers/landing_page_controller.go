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

func GetLandingPages(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	landingCollection := config.GetCollection(config.DB, "landing_pages")
	cursor, err := landingCollection.Find(ctx, bson.M{})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	defer cursor.Close(ctx)

	var pages []models.LandingPage = make([]models.LandingPage, 0)
	cursor.All(ctx, &pages)
	return c.Status(http.StatusOK).JSON(pages)
}

func CreateLandingPage(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var page models.LandingPage
	c.BodyParser(&page)

	page.ID = primitive.NewObjectID()
	page.CreatedAt = time.Now()

	landingCollection := config.GetCollection(config.DB, "landing_pages")
	landingCollection.InsertOne(ctx, page)
	return c.Status(http.StatusCreated).JSON(page)
}

func UpdateLandingPage(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	id := c.Params("id")
	objID, _ := primitive.ObjectIDFromHex(id)

	var updateData map[string]interface{}
	c.BodyParser(&updateData)

	landingCollection := config.GetCollection(config.DB, "landing_pages")
	landingCollection.UpdateOne(ctx, bson.M{"_id": objID}, bson.M{"$set": updateData})
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Page updated"})
}

func DeleteLandingPage(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	id := c.Params("id")
	objID, _ := primitive.ObjectIDFromHex(id)

	landingCollection := config.GetCollection(config.DB, "landing_pages")
	landingCollection.DeleteOne(ctx, bson.M{"_id": objID})
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Page deleted"})
}