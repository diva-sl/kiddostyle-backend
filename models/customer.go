package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Customer struct {
	ID          primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	Name        string             `json:"name" bson:"name" validate:"required"`
	Email       string             `json:"email" bson:"email" validate:"required,email"`
	Password    string             `json:"-" bson:"password"` // Hashed password
	Phone       string             `json:"phone" bson:"phone"`
	Avatar      string             `json:"avatar" bson:"avatar"`
	Status      string             `json:"status" bson:"status"` // "active", "suspended"
	TotalSpent  float64            `json:"totalSpent" bson:"totalSpent"`
	JoinedDate  time.Time          `json:"joinedDate" bson:"joinedDate"`
	Notes       []string           `json:"notes" bson:"notes"`
	TrailImages map[string]string  `json:"trailImages" bson:"trailImages"` // key: slot ("Front", "Back"), value: Base64/URL
}