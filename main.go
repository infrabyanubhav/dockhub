package main

import (
	"automation/v/db"
	"automation/v/internal/models"
	"automation/v/internal/process"
	"automation/v/queue"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize Gin server
	db.InitDB("mongodb://localhost:27017", "dock")

	server := gin.Default()

	ch, err := queue.OpenExchange()

	if err != nil {
		fmt.Println(err)
	}
	fmt.Printf("Successfully created an exchange")

	// Define credentials for Docker registry login
	cred := &process.Credentials{

		Username: "admin",
		Password: "cysi@2905",
		Url:      "https://registry.cybersolindev.com",
	}

	// Define a webhook endpoint
	server.POST("/webhook", func(ctx *gin.Context) {

		ctx.ShouldBindJSON(&models.Task)

		_, err := cred.DockerInit(models.Task.Events[0].FullName, ch)
		if err != nil {
			fmt.Print(err)
		}

		ctx.JSON(http.StatusOK, gin.H{
			"status": "Webhook triggered successfully",
		})
	})

	// Start the Gin server on port 1200
	err = server.Run(":1200")
	if err != nil {
		fmt.Printf("Error starting server: %v\n", err)
	}

}
