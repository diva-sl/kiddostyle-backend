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

func GetCoupons(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	couponCollection := config.GetCollection(config.DB, "coupons")
	cursor, err := couponCollection.Find(ctx, bson.M{})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	defer cursor.Close(ctx)

	var coupons []models.Coupon = make([]models.Coupon, 0)
	cursor.All(ctx, &coupons)
	return c.Status(http.StatusOK).JSON(coupons)
}

func CreateCoupon(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var coupon models.Coupon
	c.BodyParser(&coupon)

	coupon.ID = primitive.NewObjectID()
	coupon.CreatedAt = time.Now()

	couponCollection := config.GetCollection(config.DB, "coupons")
	couponCollection.InsertOne(ctx, coupon)
	return c.Status(http.StatusCreated).JSON(coupon)
}

func UpdateCoupon(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	id := c.Params("id")
	objID, _ := primitive.ObjectIDFromHex(id)

	var updateData map[string]interface{}
	c.BodyParser(&updateData)

	couponCollection := config.GetCollection(config.DB, "coupons")
	couponCollection.UpdateOne(ctx, bson.M{"_id": objID}, bson.M{"$set": updateData})
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Coupon details updated"})
}

func DeleteCoupon(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	id := c.Params("id")
	objID, _ := primitive.ObjectIDFromHex(id)

	couponCollection := config.GetCollection(config.DB, "coupons")
	couponCollection.DeleteOne(ctx, bson.M{"_id": objID})
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Coupon deleted"})
}