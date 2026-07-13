package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Category struct {
	ID            primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	Name          string             `json:"name" bson:"name" validate:"required"`
	Slug          string             `json:"slug" bson:"slug" validate:"required"`
	Description   string             `json:"description" bson:"description"`
	Image         string             `json:"image" bson:"image"`
	Status        string             `json:"status" bson:"status"` // "active", "inactive"
	SubCategories []string           `json:"subCategories" bson:"subCategories"`
	CreatedAt     time.Time          `json:"createdAt" bson:"createdAt"`
}