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

func GetOrders(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	orderCollection := config.GetCollection(config.DB, "orders")
	cursor, err := orderCollection.Find(ctx, bson.M{})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	defer cursor.Close(ctx)

	var orders []models.Order = make([]models.Order, 0)
	cursor.All(ctx, &orders)
	return c.Status(http.StatusOK).JSON(orders)
}

func CreateOrder(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var order models.Order
	c.BodyParser(&order)

	order.ID = primitive.NewObjectID()
	order.CreatedAt = time.Now()
	order.UpdatedAt = time.Now()

	orderCollection := config.GetCollection(config.DB, "orders")
	orderCollection.InsertOne(ctx, order)
	return c.Status(http.StatusCreated).JSON(order)
}

func UpdateOrder(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	id := c.Params("id")
	objID, _ := primitive.ObjectIDFromHex(id)

	var updateData map[string]interface{}
	c.BodyParser(&updateData)
	updateData["updatedAt"] = time.Now()

	orderCollection := config.GetCollection(config.DB, "orders")
	orderCollection.UpdateOne(ctx, bson.M{"_id": objID}, bson.M{"$set": updateData})
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Order updated"})
}

func DeleteOrder(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	id := c.Params("id")
	objID, _ := primitive.ObjectIDFromHex(id)

	orderCollection := config.GetCollection(config.DB, "orders")
	orderCollection.DeleteOne(ctx, bson.M{"_id": objID})
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Order deleted"})
}