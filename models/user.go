package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type PayoutMethod struct {
	Type          string `json:"type" bson:"type"` // "bank", "card", "paypal"
	AccountHolder string `json:"accountHolder,omitempty" bson:"accountHolder,omitempty"`
	BankName      string `json:"bankName,omitempty" bson:"bankName,omitempty"`
	AccountNumber string `json:"accountNumber,omitempty" bson:"accountNumber,omitempty"`
	RoutingCode   string `json:"routingCode,omitempty" bson:"routingCode,omitempty"`
	CardNumber    string `json:"cardNumber,omitempty" bson:"cardNumber,omitempty"`
	CardExpiry    string `json:"cardExpiry,omitempty" bson:"cardExpiry,omitempty"`
	PaypalEmail   string `json:"paypalEmail,omitempty" bson:"paypalEmail,omitempty"`
}

type User struct {
	ID           primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	Name         string             `json:"name" bson:"name" validate:"required"`
	Email        string             `json:"email" bson:"email" validate:"required,email"`
	Password     string             `json:"-" bson:"password" validate:"required"` // Excluded from JSON responses
	Role         string             `json:"role" bson:"role"` // "admin", "manager", "editor", "seller"
	VendorName   string             `json:"vendorName,omitempty" bson:"vendorName,omitempty"`
	Status       string             `json:"status" bson:"status"` // "active", "suspended"
	ProfilePic   string             `json:"profilePic" bson:"profilePic"`
	PayoutMethod *PayoutMethod      `json:"payoutMethod,omitempty" bson:"payoutMethod,omitempty"`
	CreatedAt    time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt    time.Time          `json:"updatedAt" bson:"updatedAt"`
}