package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Brand struct {
	ID          primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	Name        string             `json:"name" bson:"name" validate:"required"`
	Slug        string             `json:"slug" bson:"slug" validate:"required"`
	Logo        string             `json:"logo" bson:"logo"`
	Description string             `json:"description" bson:"description"`
	Status      string             `json:"status" bson:"status"` // "active", "inactive"
	CreatedAt   time.Time          `json:"createdAt" bson:"createdAt"`
}