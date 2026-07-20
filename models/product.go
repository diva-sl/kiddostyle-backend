package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ProductVariant struct {
	Name  string  `json:"name" bson:"name"`
	SKU   string  `json:"sku" bson:"sku"`
	Price float64 `json:"price" bson:"price"`
	Stock int     `json:"stock" bson:"stock"`
}

type Product struct {
	ID           primitive.ObjectID  `json:"id,omitempty" bson:"_id,omitempty"`
	Name         string              `json:"name" bson:"name" validate:"required"`
	Price        float64             `json:"price" bson:"price" validate:"required"`
	Description  string              `json:"description" bson:"description"`
	Images       []string            `json:"images" bson:"images"`
	Category     string              `json:"category" bson:"category" validate:"required"`
	Brand        string              `json:"brand" bson:"brand"`
	SellerID     *primitive.ObjectID `json:"sellerId,omitempty" bson:"sellerId,omitempty"`
	Vendor       string              `json:"vendor,omitempty" bson:"vendor,omitempty"`
	Stock        int                 `json:"stock" bson:"stock"`
	Discount     float64             `json:"discount" bson:"discount"`
	Rating       float64             `json:"rating" bson:"rating"`
	ReviewsCount int                 `json:"reviewsCount" bson:"reviewsCount"`
	Tags         []string            `json:"tags" bson:"tags"`
	Variants     []ProductVariant    `json:"variants" bson:"variants"`
	Status       string              `json:"status" bson:"status"` // "draft", "active", "scheduled", "archived"
	PublishedAt  *time.Time          `json:"publishedAt" bson:"publishedAt"`
	CreatedAt    time.Time           `json:"createdAt" bson:"createdAt"`
	UpdatedAt    time.Time           `json:"updatedAt" bson:"updatedAt"`
}