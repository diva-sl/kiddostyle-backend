package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Coupon struct {
	ID            primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	Code          string             `json:"code" bson:"code" validate:"required"`
	DiscountType  string             `json:"discountType" bson:"discountType" validate:"required"` // "percentage", "fixed"
	DiscountValue float64            `json:"discountValue" bson:"discountValue" validate:"required"`
	MinPurchase   float64            `json:"minPurchase" bson:"minPurchase"`
	ExpiryDate    time.Time          `json:"expiryDate" bson:"expiryDate"`
	Active        bool               `json:"active" bson:"active"`
	UsageLimit    int                `json:"usageLimit" bson:"usageLimit"`
	UsageCount    int                `json:"usageCount" bson:"usageCount"`
	CreatedAt     time.Time          `json:"createdAt" bson:"createdAt"`
}