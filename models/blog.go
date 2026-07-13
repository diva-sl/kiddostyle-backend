package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Article struct {
	ID          primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	Title       string             `json:"title" bson:"title" validate:"required"`
	Slug        string             `json:"slug" bson:"slug" validate:"required"`
	Content     string             `json:"content" bson:"content"`
	Summary     string             `json:"summary" bson:"summary"`
	Author      string             `json:"author" bson:"author"`
	Image       string             `json:"image" bson:"image"`
	Tags        []string           `json:"tags" bson:"tags"`
	Status      string             `json:"status" bson:"status"` // "draft", "published"
	PublishedAt time.Time          `json:"publishedAt" bson:"publishedAt"`
}