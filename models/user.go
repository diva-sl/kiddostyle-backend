package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	ID         primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	Name       string             `json:"name" bson:"name" validate:"required"`
	Email      string             `json:"email" bson:"email" validate:"required,email"`
	Password   string             `json:"-" bson:"password" validate:"required"` // Excluded from JSON responses
	Role       string             `json:"role" bson:"role"` // "admin", "manager", "editor", "seller"
	Status     string             `json:"status" bson:"status"` // "active", "suspended"
	ProfilePic string             `json:"profilePic" bson:"profilePic"`
	CreatedAt  time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt  time.Time          `json:"updatedAt" bson:"updatedAt"`
}