package services

import (
	"automation/v/internal/models"
	"context"
	"fmt"

	"github.com/docker/docker/client"
)

func Update_task(ctx context.Context, cli *client.Client) ([]string, error) {

	//will update the task qeue with the container

	//update container will execute remove update and healthcheck on the containers

	var task []string

	for _, container := range models.Items {

		fmt.Println("the container is this", container.Name)

		task = append(task, container.ID)

	}

	_, err := UpdateContainers(cli, ctx, task)

	if err != nil {

		fmt.Print(err)

	}

	return task, err

}
