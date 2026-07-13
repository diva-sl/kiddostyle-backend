package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Review struct {
	ID           primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	ProductID    primitive.ObjectID `json:"productId" bson:"productId"`
	ProductName  string             `json:"productName" bson:"productName"`
	CustomerName string             `json:"customerName" bson:"customerName" validate:"required"`
	Rating       int                `json:"rating" bson:"rating" validate:"required,min=1,max=5"`
	Comment      string             `json:"comment" bson:"comment"`
	Status       string             `json:"status" bson:"status"` // "pending", "approved", "rejected"
	CreatedAt    time.Time          `json:"createdAt" bson:"createdAt"`
}