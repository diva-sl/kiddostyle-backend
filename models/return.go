package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ReturnItem struct {
	ProductID primitive.ObjectID `json:"productId" bson:"productId"`
	Name      string             `json:"name" bson:"name"`
	Quantity  int                `json:"quantity" bson:"quantity"`
}

type Return struct {
	ID           primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	OrderNumber  string             `json:"orderNumber" bson:"orderNumber" validate:"required"`
	CustomerName string             `json:"customerName" bson:"customerName" validate:"required"`
	Items        []ReturnItem       `json:"items" bson:"items"`
	Reason       string             `json:"reason" bson:"reason" validate:"required"`
	Status       string             `json:"status" bson:"status"` // "pending", "approved", "rejected", "refunded"
	RefundAmount float64            `json:"refundAmount" bson:"refundAmount"`
	RequestedAt  time.Time          `json:"requestedAt" bson:"requestedAt"`
}