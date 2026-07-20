package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type OrderItem struct {
	ProductID primitive.ObjectID  `json:"productId" bson:"productId"`
	SellerID  *primitive.ObjectID `json:"sellerId,omitempty" bson:"sellerId,omitempty"`
	Name      string              `json:"name" bson:"name"`
	Price     float64             `json:"price" bson:"price"`
	Quantity  int                 `json:"quantity" bson:"quantity"`
	Image     string              `json:"image" bson:"image"`
}

type OrderCustomer struct {
	Name  string `json:"name" bson:"name"`
	Email string `json:"email" bson:"email"`
	Phone string `json:"phone" bson:"phone"`
}

type Order struct {
	ID            primitive.ObjectID  `json:"id,omitempty" bson:"_id,omitempty"`
	OrderNumber   string              `json:"orderNumber" bson:"orderNumber"`
	SellerID      *primitive.ObjectID `json:"sellerId,omitempty" bson:"sellerId,omitempty"`
	Customer      OrderCustomer       `json:"customer" bson:"customer"`
	Items         []OrderItem         `json:"items" bson:"items"`
	TotalAmount   float64             `json:"totalAmount" bson:"totalAmount"`
	Status        string              `json:"status" bson:"status"` // "pending", "processing", "shipped", "delivered", "cancelled"
	PaymentMethod string              `json:"paymentMethod" bson:"paymentMethod"`
	PaymentStatus string              `json:"paymentStatus" bson:"paymentStatus"` // "pending", "paid", "failed", "refunded"
	CreatedAt     time.Time           `json:"createdAt" bson:"createdAt"`
	UpdatedAt     time.Time           `json:"updatedAt" bson:"updatedAt"`
}