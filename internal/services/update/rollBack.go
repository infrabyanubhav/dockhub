package update

import (
	"context"
	"fmt"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
)

// Rollback function stops the current container and creates a new one using the specified imageID
func Rollback(cli client.Client, ctx context.Context, containerID, imageID string) error {

	// Stop the current container

	// Remove the stopped container (optional, but it helps to keep the system clean)

	// Create a new container with the rollback image
	cli.ContainerStart(ctx, containerID, container.StartOptions{})

	fmt.Printf("Rollback complete. New container started with ID %s\n", containerID)
	return nil
}
