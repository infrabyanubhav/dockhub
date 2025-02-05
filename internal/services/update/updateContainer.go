package update

import (
	"fmt"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/docker/client"
	"github.com/docker/docker/pkg/namesgenerator"
	"github.com/docker/go-connections/nat"
	v1 "github.com/opencontainers/image-spec/specs-go/v1"
	"golang.org/x/net/context"
)

// UpdateContainers creates a container and adds a health check with port binding
func UpdateContainers(cli client.Client, ctx context.Context, imageID string) (string, error) {

	// Generate a random name for the container
	name := namesgenerator.GetRandomName(1)

	// Define the health check
	healthCheck := container.HealthConfig{
		Test:     []string{"CMD", "curl", "-f", "http://localhost:80/health"}, // Example health check (curl request to a health endpoint)
		Interval: 10 * time.Second,                                            // Run health check every 10 seconds
		Timeout:  5 * time.Second,                                             // Timeout after 5 seconds
		Retries:  3,                                                           // Retry 3 times before marking the container as unhealthy
	}

	// Define ports to expose in the container
	exposedPorts := nat.PortSet{
		"80/tcp":  struct{}{},
		"443/tcp": struct{}{},
	}

	// Define port bindings (mapping host ports to container ports)
	portBindings := nat.PortMap{

		"80/tcp": []nat.PortBinding{

			{HostIP: "127.0.0.1", HostPort: "80"},
		},

		"443/tcp": []nat.PortBinding{

			{HostIP: "127.0.0.1", HostPort: "443"},
		},
	}

	// Create the container with the health check and port bindings
	response, err := cli.ContainerCreate(ctx, &container.Config{

		Image:        imageID,
		Healthcheck:  &healthCheck,
		ExposedPorts: exposedPorts,
	}, &container.HostConfig{

		PortBindings: portBindings,
	}, &network.NetworkingConfig{}, &v1.Platform{}, name)

	if err != nil {
		// Handle error if container creation fails
		fmt.Println("Error creating a container:", err)
		return "unknown", err
	}

	// Start the container
	err = cli.ContainerStart(ctx, response.ID, container.StartOptions{})
	if err != nil {
		fmt.Println("Error starting the container:", err)
		return "error", err
	}

	// Return the container ID if creation is successful

	return response.ID, nil
}
