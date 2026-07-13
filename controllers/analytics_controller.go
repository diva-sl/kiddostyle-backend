package controllers

import (
	"context"
	"net/http"
	"time"

	"kiddostyle-backend/config"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

func GetDashboardAnalytics(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 1. Fetch counts
	productCol := config.GetCollection(config.DB, "products")
	orderCol := config.GetCollection(config.DB, "orders")
	customerCol := config.GetCollection(config.DB, "customers")

	totalProducts, _ := productCol.CountDocuments(ctx, bson.M{})
	totalOrders, _ := orderCol.CountDocuments(ctx, bson.M{})
	totalCustomers, _ := customerCol.CountDocuments(ctx, bson.M{})

	// 2. Aggregate total sales volume
	pipeline := bson.A{
		bson.M{"$match": bson.M{"paymentStatus": "paid"}},
		bson.M{"$group": bson.M{
			"_id":        nil,
			"totalSales": bson.M{"$sum": "$totalAmount"},
		}},
	}
	cursor, err := orderCol.Aggregate(ctx, pipeline)
	
	var totalSales float64 = 0.0
	if err == nil && cursor.Next(ctx) {
		var result struct {
			TotalSales float64 `bson:"totalSales"`
		}
		cursor.Decode(&result)
		totalSales = result.TotalSales
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"productsCount":  totalProducts,
		"ordersCount":    totalOrders,
		"customersCount": totalCustomers,
		"totalSales":     totalSales,
	})
}