package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Banner struct {
	ID        primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	Title     string             `json:"title" bson:"title" validate:"required"`
	Subtitle  string             `json:"subtitle" bson:"subtitle"`
	Image     string             `json:"image" bson:"image"`
	Link      string             `json:"link" bson:"link"`
	Position  string             `json:"position" bson:"position"` // "hero", "middle", "footer"
	Active    bool               `json:"active" bson:"active"`
	CreatedAt time.Time          `json:"createdAt" bson:"createdAt"`
}