package process

import (
	"automation/v/db"
	"automation/v/internal/models"

	"automation/v/internal/services/database"
	"automation/v/queue"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/api/types/registry"
	"github.com/docker/docker/client"
	amqp "github.com/rabbitmq/amqp091-go"
)

type Credentials struct {
	Username string
	Password string
	Url      string
}

// DockerInit initializes Docker client, pulls the image, and saves associated container info to MongoDB
func (c *Credentials) DockerInit(fullname string, ch *amqp.Channel) (*client.Client, error) {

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
		return nil, fmt.Errorf("error creating Docker client: %v", err)
	}

	// Registry login
	message, err := cli.RegistryLogin(ctx, *authentication)
	if err != nil {
		return nil, fmt.Errorf("failed to authenticate with registry: %v", err)
	}
	fmt.Println("Login Successful:", message.Status)

	// Pull the image

	webhooktask := models.Task // This should be populated from some source like a message queue

	var payload *string

	// Make sure webhooktask is populated correctly
	if len(webhooktask.Events) == 0 {
		return nil, fmt.Errorf("no events found in webhook task")
	}

	for _, b := range webhooktask.Events {
		load := fmt.Sprintf("registry.cybersolindev.com/%s/%s:%s", b.RepoName, b.FullName, b.Tag)
		payload = &load
	}

	authBytes, _ := json.Marshal(authentication)
	authEncoded := base64.StdEncoding.EncodeToString(authBytes)
	response, err := cli.ImagePull(ctx, *payload, image.PullOptions{
		RegistryAuth: authEncoded,
	})
	if err != nil {
		return nil, fmt.Errorf("error pulling image: %v", err)
	}
	defer response.Close()

	// Read the pull response
	if _, err := io.Copy(io.Discard, response); err != nil {
		return nil, fmt.Errorf("error reading image pull response: %v", err)
	}

	// Get actual image ID
	imageInspect, _, err := cli.ImageInspectWithRaw(ctx, *payload)
	if err != nil {
		return nil, fmt.Errorf("error inspecting image: %v", err)
	}
	imageID := imageInspect.ID

	// Get container details
	containers, err := cli.ContainerList(ctx, container.ListOptions{All: true})
	if err != nil {
		return nil, fmt.Errorf("error getting containers: %v", err)
	}

	// For each container, gather details and save them
	for _, container := range containers {
		// Normalize the image name by removing the @sha256 part

		containerDetails, err := cli.ContainerInspect(ctx, container.ID)

		if err != nil {
			fmt.Printf("Error inspecting container %s: %v\n", container.ID, err)
			continue
		}

		if containerDetails.Image == imageID || containerDetails.Image == *payload {
			// Fetch container health status (check if health is configured)

			health := "unknown"
			if containerDetails.State.Health != nil {
				health = containerDetails.State.Health.Status
			}

			// Collect container info
			containerID := container.ID
			containerName := container.Names[0]
			status := container.Status

			if containerDetails.State.ExitCode == 0 {

				fmt.Println("Currently working with new image", imageID)

			}

			createdAt := time.Unix(container.Created, 0).Format(time.RFC3339)
			ports := []string{}

			for port := range containerDetails.NetworkSettings.Ports {
				ports = append(ports, fmt.Sprintf("%s:%s", port.Proto(), port.Port()))
			}

			// Check if the container is already saved in MongoDB

			if database.CheckList(containerID, *payload) {

				fmt.Println("Entry All ready exist")

			}

			// Save the container info along with the image ID in MongoDB

			models.DB_REPO = &models.Repo{

				FullName:    models.Task.Events[0].Project,
				RepoName:    models.Task.Events[0].RepoName,
				Tag:         models.Task.Events[0].Tag,
				Project:     models.Task.Events[0].Project,
				TriggerTime: models.Task.Events[0].TriggerTime,
				ImageID:     models.Task.Events[0].ImageID,
				ProjectType: models.Task.Events[0].ProjectType,
			}

			err = db.AddNewImageIDAndContainer(*payload, imageID, containerID, containerName, status, health, createdAt, ports)

			if err != nil {
				fmt.Printf("Error saving container %s details to DB: %v\n", containerName, err)
				continue
			}
			fmt.Printf("Container %s details saved successfully for image %s.\n", containerName, fullname)
		}
	}

	// Queue the update operation
	record := models.Records{

		Event:     "Updated",
		Operation: "Insert",
		ImageName: fullname,
		ImageId:   imageID,
		Time:      time.Now(),
	}

	err = queue.BindQueue(&record, ch)
	if err != nil {
		fmt.Printf("Error binding to queue: %v\n", err)
	}

	return cli, nil
}
