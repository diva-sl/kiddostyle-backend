package controllers

import (
	"context"
	"net/http"
	"time"

	"kiddostyle-backend/config"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func GetDashboardAnalytics(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	productCol := config.GetCollection(config.DB, "products")
	orderCol := config.GetCollection(config.DB, "orders")
	customerCol := config.GetCollection(config.DB, "customers")

	productFilter := bson.M{}
	orderFilter := bson.M{}

	sellerIDParam := c.Query("sellerId")
	if sellerIDParam != "" {
		if sObjID, err := primitive.ObjectIDFromHex(sellerIDParam); err == nil {
			productFilter["sellerId"] = sObjID
			orderFilter["$or"] = []bson.M{
				{"sellerId": sObjID},
				{"items.sellerId": sObjID},
			}
		}
	}

	totalProducts, _ := productCol.CountDocuments(ctx, productFilter)
	totalOrders, _ := orderCol.CountDocuments(ctx, orderFilter)
	totalCustomers, _ := customerCol.CountDocuments(ctx, bson.M{})

	// Aggregate sales volume
	matchStage := bson.M{"paymentStatus": "paid"}
	if len(orderFilter) > 0 {
		for k, v := range orderFilter {
			matchStage[k] = v
		}
	}

	pipeline := bson.A{
		bson.M{"$match": matchStage},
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

	marketplaceFees := totalSales * 0.12
	shippingCosts := totalSales * 0.04
	availableBalance := totalSales - marketplaceFees - shippingCosts

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"productsCount":    totalProducts,
		"ordersCount":      totalOrders,
		"customersCount":   totalCustomers,
		"totalSales":       totalSales,
		"availableBalance": availableBalance,
		"marketplaceFees":  marketplaceFees,
		"shippingCosts":    shippingCosts,
	})
}