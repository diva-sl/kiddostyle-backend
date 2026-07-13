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

func GetReturns(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	returnCollection := config.GetCollection(config.DB, "returns")
	cursor, err := returnCollection.Find(ctx, bson.M{})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	defer cursor.Close(ctx)

	var returns []models.Return = make([]models.Return, 0)
	cursor.All(ctx, &returns)
	return c.Status(http.StatusOK).JSON(returns)
}

func CreateReturnRequest(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var returnReq models.Return
	c.BodyParser(&returnReq)

	returnReq.ID = primitive.NewObjectID()
	returnReq.RequestedAt = time.Now()
	returnReq.Status = "pending"

	returnCollection := config.GetCollection(config.DB, "returns")
	returnCollection.InsertOne(ctx, returnReq)
	return c.Status(http.StatusCreated).JSON(returnReq)
}

func UpdateReturn(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	id := c.Params("id")
	objID, _ := primitive.ObjectIDFromHex(id)

	var updateData map[string]interface{}
	c.BodyParser(&updateData)

	returnCollection := config.GetCollection(config.DB, "returns")
	returnCollection.UpdateOne(ctx, bson.M{"_id": objID}, bson.M{"$set": updateData})
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Return updated"})
}