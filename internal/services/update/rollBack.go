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
	err := cli.ContainerRemove(ctx, containerID, container.RemoveOptions{Force: true})
	if err != nil {

		fmt.Printf("Error removing container %s: %v\n", containerID, err)

		return err
	}

	// Create a new container with the rollback image
	response, err := cli.ContainerCreate(ctx, &container.Config{

		Image: imageID, // Use the rollback image ID

	}, &container.HostConfig{}, nil, nil, "") // HostConfig and other settings can be customized

	if err != nil {

		fmt.Printf("Error creating new container with image %s: %v\n", imageID, err)

		return err
	}

	// Start the newly created container
	err = cli.ContainerStart(ctx, response.ID, container.StartOptions{})

	if err != nil {

		fmt.Printf("Error starting container %s: %v\n", response.ID, err)

		return err
	}

	fmt.Printf("Rollback complete. New container started with ID %s\n", response.ID)
	return nil
}
