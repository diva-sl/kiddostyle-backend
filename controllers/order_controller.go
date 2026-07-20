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

// GetOrders returns orders with optional sellerId filter
func GetOrders(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	orderCol := config.GetCollection(config.DB, "orders")
	filter := bson.M{}

	sellerIDParam := c.Query("sellerId")
	if sellerIDParam != "" {
		if sObjID, err := primitive.ObjectIDFromHex(sellerIDParam); err == nil {
			filter["$or"] = []bson.M{
				{"sellerId": sObjID},
				{"items.sellerId": sObjID},
			}
		}
	}

	cursor, err := orderCol.Find(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch orders"})
	}
	defer cursor.Close(ctx)

	var orders []models.Order
	if err := cursor.All(ctx, &orders); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to decode orders"})
	}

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