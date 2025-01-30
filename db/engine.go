package db

import (
	"automation/v/internal/models"
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Container represents the structure of a container associated with an image
type Container struct {
	ContainerID   string   `bson:"container_id"`
	ContainerName string   `bson:"container_name"`
	Status        string   `bson:"status"`
	Health        string   `bson:"health"`
	CreatedAt     string   `bson:"created_at"`
	Ports         []string `bson:"ports"`
}

// ImageIDWithTime represents an image ID with its associated timestamp
type ImageIDWithTime struct {
	ImageID string `bson:"image_id"`
	AddedAt string `bson:"added_at"` // Time when the image ID was added
}

// Image represents the structure of an image document in MongoDB
type Image struct {
	ImageName  string            `bson:"image_name"`
	ImageIDs   []ImageIDWithTime `bson:"image_ids"` // Updated to include timestamp
	Containers []Container       `bson:"containers"`
}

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
func AddNewImageIDAndContainer(imageName, imageID, containerID, containerName, status, health string, createdAt string, ports []string) error {
	collection := db.Collection("images")

	// Prepare the container data
	container := Container{
		ContainerID:   containerID,
		ContainerName: containerName,
		Status:        status,
		Health:        health,
		CreatedAt:     createdAt,
		Ports:         ports,
	}

	// Add the image ID along with the current timestamp
	imageIDWithTime := ImageIDWithTime{
		ImageID: imageID,
		AddedAt: time.Now().Format(time.RFC3339), // Current time in ISO 8601 format
	}

	// Find the image document by name and update it
	filter := bson.M{"image_name": imageName, "repo": models.DB_REPO}

	update := bson.M{
		"$push": bson.M{
			"image_ids":  imageIDWithTime, // Add the image ID with timestamp
			"containers": container,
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
func GetImageDetails(imageName string) (*Image, error) {
	collection := db.Collection("images")
	filter := bson.M{
		"image_name": imageName,
	}

	var result Image
	err := collection.FindOne(context.TODO(), filter).Decode(&result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// GetContainerByImageIDAndContainerID fetches a specific container for a given imageName and containerID
func GetContainerByImageIDAndContainerID(imageName, containerID string) (*Container, error) {
	collection := db.Collection("images")
	filter := bson.M{"image_name": imageName, "containers.container_id": containerID}

	var image Image
	err := collection.FindOne(context.TODO(), filter).Decode(&image)
	if err != nil {
		return nil, err
	}

	// Search for the container in the containers array
	for _, container := range image.Containers {
		if container.ContainerID == containerID {
			return &container, nil
		}
	}

	return nil, errors.New("container not found")
}
