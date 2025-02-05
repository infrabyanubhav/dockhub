package process

import (
	"automation/v/db"
	"automation/v/internal/controller"
	"automation/v/internal/models"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/api/types/registry"
	"github.com/docker/docker/client"
)

type Credentials struct {
	Username string
	Password string
	Url      string
}

// DockerInit initializes Docker client, pulls the image, and saves associated container info to MongoDB
func (c *Credentials) DockerInit() (string, error) {
	fmt.Println("Initiating call to Docker daemon.")

	// Docker registry authentication
	authentication := &registry.AuthConfig{
		Username:      c.Username,
		Password:      c.Password,
		ServerAddress: c.Url,
	}

	// Set up context with a timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	// Initialize Docker client
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return "", fmt.Errorf("error creating Docker client: %v", err)
	}

	// Registry login
	message, err := cli.RegistryLogin(ctx, *authentication)
	if err != nil {
		return "", fmt.Errorf("failed to authenticate with registry: %v", err)
	}
	fmt.Println("Login Successful:", message.Status)

	// Initialize webhooktask
	webhooktask := models.Task // This should be populated from some source like a message queue

	// Use the adapter method to convert webhooktask data to an Event
	event := webhooktask.Adapter()

	// Ensure the event is valid (non-nil)
	if event == nil {
		return "", fmt.Errorf("no valid event found in webhook task")
	}

	// Prepare payload for pulling the Docker image
	payload := event.ResourceURL

	// Convert authentication to base64 encoded string
	authBytes, _ := json.Marshal(authentication)
	authEncoded := base64.StdEncoding.EncodeToString(authBytes)

	// Pull the image from the registry
	response, err := cli.ImagePull(ctx, payload, image.PullOptions{
		RegistryAuth: authEncoded,
	})
	if err != nil {
		return "", fmt.Errorf("error pulling image: %v", err)
	}
	defer response.Close()

	// Read the pull response
	if _, err := io.Copy(io.Discard, response); err != nil {
		return "", fmt.Errorf("error reading image pull response: %v", err)
	}

	// Get the actual image ID after pulling
	imageInspect, _, err := cli.ImageInspectWithRaw(ctx, payload)
	if err != nil {
		return "", fmt.Errorf("error inspecting image: %v", err)
	}
	imageID := imageInspect.ID

	// Save the container and image details to MongoDB
	err = db.AddNewImageIDAndContainer(payload, imageID)
	if err != nil {
		fmt.Printf("Error saving container %s details to DB: %v\n", imageID, err)
		return "", err
	}
	fmt.Println("Container details saved successfully for image", payload)

	// Execute commands inside the container (if required)
	_, err = controller.ContainerExec(cli, ctx, &payload)
	if err != nil {
		return "", fmt.Errorf("error executing commands in container: %v", err)
	}

	return "SUCCESS", nil
}
