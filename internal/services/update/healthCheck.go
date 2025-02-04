package update

import (
	"context"
	"fmt"
	"os/exec"
	"time"

	"github.com/docker/docker/client"
)

// ConductHealthCheck performs a health check on the container by making a curl request to its health endpoint.
func ConductHealthCheck(cli client.Client, ctx context.Context, cntID string) error {

	fmt.Println("Conducting Health check")

	// Define the number of attempts for the health check
	const maxRetries = 5
	var attempt int

	// Assume the container's health check URL is on port 80 (or adjust as necessary)
	url := "http://localhost:80/health" // Example URL, adjust for your container's health check endpoint

	// Perform the health check with retries
	for attempt = 1; attempt <= maxRetries; attempt++ {
		// Execute a curl command to check the health of the container
		cmd := exec.Command("curl", "-f", url) // -f ensures curl returns an error code on failure
		err := cmd.Run()

		// If the curl command was successful, the health check passed
		if err == nil {
			fmt.Printf("Health check successful for container %s on attempt %d\n", cntID, attempt)
			return nil
		}

		// If the curl failed, log the error and retry
		fmt.Printf("Health check failed for container %s on attempt %d: %v\n", cntID, attempt, err)

		// Wait for 2 seconds before retrying
		time.Sleep(2 * time.Second)
	}

	// If all retries fail, return an error
	return fmt.Errorf("health check failed for container %s after %d attempts", cntID, maxRetries)
}
