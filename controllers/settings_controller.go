package controllers

import (
	"context"
	"net/http"
	"time"

	"kiddostyle-backend/config"
	"kiddostyle-backend/models"

	fiber "github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func GetSettings(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	settingsCollection := config.GetCollection(config.DB, "settings")
	var settings models.Settings

	err := settingsCollection.FindOne(ctx, bson.M{}).Decode(&settings)
	if err != nil {
		// Return empty settings object if none initialized
		return c.Status(http.StatusOK).JSON(models.Settings{})
	}
	return c.Status(http.StatusOK).JSON(settings)
}

func UpdateSettings(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var settingsData map[string]interface{}
	c.BodyParser(&settingsData)

	settingsCollection := config.GetCollection(config.DB, "settings")
	
	// Upsert query (create if doesn't exist, else update first matched item)
	_, err := settingsCollection.UpdateOne(
		ctx, 
		bson.M{}, 
		bson.M{"$set": settingsData}, 
		&options.UpdateOptions{Upsert: &[]bool{true}[0]},
	)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Settings updated"})
}