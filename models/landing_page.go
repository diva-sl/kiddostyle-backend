package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type LandingPage struct {
	ID              primitive.ObjectID     `json:"id,omitempty" bson:"_id,omitempty"`
	Title           string                 `json:"title" bson:"title" validate:"required"`
	Slug            string                 `json:"slug" bson:"slug" validate:"required"`
	Content         map[string]interface{} `json:"content" bson:"content"` // JSON design config
	Active          bool                   `json:"active" bson:"active"`
	MetaTitle       string                 `json:"metaTitle" bson:"metaTitle"`
	MetaDescription string                 `json:"metaDescription" bson:"metaDescription"`
	CreatedAt       time.Time              `json:"createdAt" bson:"createdAt"`
}