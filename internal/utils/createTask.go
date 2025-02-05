package utils

import (
	"automation/v/internal/models"
	"context"
	"fmt"

	"github.com/docker/docker/client"
)

// CreateTask creates tasks based on right node container IDs
func CreateTask(cli client.Client, ctx context.Context, left models.Nodes, right models.Nodes) (*models.Tasklist, error) {

	// Get list of containers from right node

	fmt.Println("Updating task qeue")

	for _, containerID := range right.ContainerID {

		models.StartTask.Q = append(models.StartTask.Q, containerID)

	}

	// Return the created task list
	return models.StartTask, nil
}
