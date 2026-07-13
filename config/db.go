package config

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

var DB *mongo.Client

// ConnectDB connects to MongoDB Atlas using the URI in environment variables
func ConnectDB() *mongo.Client {
	mongoURI := os.Getenv("MONGODB_URI")
	if mongoURI == "" {
		log.Fatal("MONGODB_URI is not set in environment variables")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
	if err != nil {
		log.Fatal("Failed to connect to MongoDB:", err)
	}

	// Ping database to verify connection
	err = client.Ping(ctx, nil)
	if err != nil {
		log.Fatal("Failed to ping MongoDB:", err)
	}

	fmt.Println("Successfully connected to MongoDB Atlas!")
	DB = client

	// Seed default admin user on startup
	SeedAdmin(client)

	return client
}

// GetCollection returns a MongoDB collection helper
func GetCollection(client *mongo.Client, collectionName string) *mongo.Collection {
	dbName := os.Getenv("DB_NAME")
	if dbName == "" {
		dbName = "kiddostyle"
	}
	return client.Database(dbName).Collection(collectionName)
}

// SeedAdmin seeds the default admin user if not present
func SeedAdmin(client *mongo.Client) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	userCol := GetCollection(client, "users")

	// Check if admin already exists by email
	var result bson.M
	err := userCol.FindOne(ctx, bson.M{"email": "diva@kiddostyle.com"}).Decode(&result)
	if err == nil {
		return // Admin already exists
	}

	// Hash password diva@123
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("diva@123"), bcrypt.DefaultCost)
	if err != nil {
		log.Println("Failed to hash admin password during seeding:", err)
		return
	}

	adminUser := bson.M{
		"name":      "Divakaran S",
		"email":     "diva@kiddostyle.com",
		"password":  string(hashedPassword),
		"role":      "admin",
		"status":    "active",
		"createdAt": time.Now(),
		"updatedAt": time.Now(),
	}

	_, err = userCol.InsertOne(ctx, adminUser)
	if err != nil {
		log.Println("Failed to seed admin user:", err)
	} else {
		fmt.Println("Successfully seeded default Admin User (diva@kiddostyle.com)!")
	}
}
