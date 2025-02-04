package db

import (
	"automation/v/db/models"
	"context"

	"fmt"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Initialize MongoDB connection
var db *mongo.Database

// InitDB initializes MongoDB client and database
func InitDB(uri, dbName string) {

	fmt.Println("InitDB function called") // Debug print

	client, err := mongo.Connect(context.TODO(), options.Client().ApplyURI(uri))
	if err != nil {
		log.Fatalf("MongoDB Connection Failed: %v", err)
	}

	err = client.Ping(context.TODO(), nil)
	if err != nil {
		log.Fatalf("MongoDB Ping Failed: %v", err)
	}

	fmt.Println("MongoDB Connected Successfully")
	db = client.Database(dbName)

}

// AddNewImageIDAndContainer adds a new image ID and container information to MongoDB
func AddNewImageIDAndContainer(imageName string, imageID string) error {

	collection := db.Collection("images")

	// Prepare the container data

	// Add the image ID along with the current timestamp
	imageIDWithTime := models.ImageIDWithTime{
		ImageID: imageID,
		AddedAt: time.Now().Format(time.RFC3339), // Current time in ISO 8601 format
	}

	// Find the image document by name and update it
	filter := bson.M{"image_name": imageName, "repo": models.DB_REPO}

	update := bson.M{
		"$set": bson.M{
			"repo": models.DB_REPO, // Correct usage of $set
		},
		"$push": bson.M{
			"image_ids": imageIDWithTime, // Add the image ID with timestamp

		},
	}

	// Use upsert to insert if the image document doesn't exist
	opts := options.Update().SetUpsert(true)

	_, err := collection.UpdateOne(context.TODO(), filter, update, opts)

	if err != nil {
		return err
	}

	return nil
}

// GetImageDetails returns all image and container details for a specific image name
func GetImageDetails(imageName string) (*models.Imagemodel, error) {

	collection := db.Collection("images")

	filter := bson.M{

		"image_name": imageName,
	}

	var result models.Imagemodel

	err := collection.FindOne(context.TODO(), filter).Decode(&result)

	if err != nil {

		return nil, err

	}

	return &result, nil

}

// GetContainerByImageIDAndContainerID fetches a specific container for a given imageName and containerID
