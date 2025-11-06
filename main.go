package main

import (
	"automation/v/db"
	"automation/v/internal/models"
	"automation/v/internal/process"
	"fmt"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables from .env file
	if err := godotenv.Load(); err != nil {
		fmt.Println("Warning: Error loading .env file:", err)
	}

	// Get MongoDB connection details from environment variables
	mongoURI := os.Getenv("MONGODB_URI")
	mongoDBName := os.Getenv("MONGODB_DB_NAME")

	// Use defaults if environment variables are not set
	if mongoURI == "" {
		mongoURI = "mongodb://localhost:27017"
	}
	if mongoDBName == "" {
		mongoDBName = "dock"
	}

	// Initialize Gin server
	db.InitDB(mongoURI, mongoDBName)

	server := gin.Default()

	fmt.Printf("Successfully created an exchange")

	// Define credentials for Docker registry login

	// Define a webhook endpoint
	server.POST("/webhook", func(ctx *gin.Context) {

		ctx.ShouldBindJSON(&models.Task)

		_, err := process.DockerInit()

		if err != nil {

			fmt.Println("Error initialising docker demon")
		}

		if err != nil {

			fmt.Print(err)

			ctx.JSON(http.StatusOK, gin.H{

				"status": "Error in webhook",
			})
		}

		ctx.JSON(http.StatusOK, gin.H{

			"status": "Webhook triggered successfully",
		})
	})

	// Get server port from environment variable
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "1200"
	}

	// Start the Gin server
	err := server.Run(":" + port)

	if err != nil {

		fmt.Printf("Error starting server: %v\n", err)

	}

}
