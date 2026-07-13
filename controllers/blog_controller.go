package controllers

import (
	"context"
	"net/http"
	"time"

	"kiddostyle-backend/config"
	"kiddostyle-backend/models"

	fiber "github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func GetArticles(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	blogCollection := config.GetCollection(config.DB, "blog")
	cursor, err := blogCollection.Find(ctx, bson.M{})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	defer cursor.Close(ctx)

	var articles []models.Article = make([]models.Article, 0)
	cursor.All(ctx, &articles)
	return c.Status(http.StatusOK).JSON(articles)
}

func CreateArticle(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var article models.Article
	c.BodyParser(&article)

	article.ID = primitive.NewObjectID()
	article.PublishedAt = time.Now()

	blogCollection := config.GetCollection(config.DB, "blog")
	blogCollection.InsertOne(ctx, article)
	return c.Status(http.StatusCreated).JSON(article)
}

func UpdateArticle(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	id := c.Params("id")
	objID, _ := primitive.ObjectIDFromHex(id)

	var updateData map[string]interface{}
	c.BodyParser(&updateData)

	blogCollection := config.GetCollection(config.DB, "blog")
	blogCollection.UpdateOne(ctx, bson.M{"_id": objID}, bson.M{"$set": updateData})
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Article updated successfully"})
}

func DeleteArticle(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	id := c.Params("id")
	objID, _ := primitive.ObjectIDFromHex(id)

	blogCollection := config.GetCollection(config.DB, "blog")
	blogCollection.DeleteOne(ctx, bson.M{"_id": objID})
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Article deleted"})
}