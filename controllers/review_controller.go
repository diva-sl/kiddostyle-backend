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

func GetReviews(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	reviewCollection := config.GetCollection(config.DB, "reviews")
	cursor, err := reviewCollection.Find(ctx, bson.M{})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	defer cursor.Close(ctx)

	var reviews []models.Review = make([]models.Review, 0)
	cursor.All(ctx, &reviews)
	return c.Status(http.StatusOK).JSON(reviews)
}

func CreateReview(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var review models.Review
	c.BodyParser(&review)

	review.ID = primitive.NewObjectID()
	review.CreatedAt = time.Now()
	review.Status = "pending"

	reviewCollection := config.GetCollection(config.DB, "reviews")
	reviewCollection.InsertOne(ctx, review)
	return c.Status(http.StatusCreated).JSON(review)
}

func UpdateReviewStatus(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	id := c.Params("id")
	objID, _ := primitive.ObjectIDFromHex(id)

	var statusData map[string]string
	c.BodyParser(&statusData)

	reviewCollection := config.GetCollection(config.DB, "reviews")
	reviewCollection.UpdateOne(ctx, bson.M{"_id": objID}, bson.M{"$set": bson.M{"status": statusData["status"]}})
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Review status updated"})
}

func DeleteReview(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	id := c.Params("id")
	objID, _ := primitive.ObjectIDFromHex(id)

	reviewCollection := config.GetCollection(config.DB, "reviews")
	reviewCollection.DeleteOne(ctx, bson.M{"_id": objID})
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Review deleted"})
}