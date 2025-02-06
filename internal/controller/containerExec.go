package controller

import (
	"automation/v/internal/models"
	"automation/v/internal/services/update"
	"automation/v/internal/utils"
	"automation/v/nodes"
	"context"
	"fmt"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
)

func ContainerExec(cli *client.Client, ctx context.Context, payload *string) (string, error) {

	left, right, err := nodes.CreateTree(cli, ctx, payload)

	var cloneid string

	if err != nil {

		fmt.Println(err)
	}

	if len(right.ContainerID) == 0 {

		update.UpdateContainers(*cli, ctx, left.ID)

		return "only oiine instance running", nil

	}

	if len(right.ContainerID) == 1 {

		cloneid = update.CloneContainer(cli, ctx, right.ID)

	}

	utils.CreateTask(*cli, ctx, left, right)

	for _, containerID := range models.StartTask.Q {

		err := update.StopContainer(*cli, ctx, containerID)

		if err != nil {

			fmt.Println(err)

		}

		message, err := update.UpdateContainers(*cli, ctx, left.ID)

		if err != nil {

			fmt.Print("Error updating container")

		}

		err = update.ConductHealthCheck(*cli, ctx, message)

		if err != nil {

			update.Rollback(*cli, ctx, containerID, right.ID)
		}

	}

	utils.ClearResources()

	cli.ContainerRemove(ctx, cloneid, container.RemoveOptions{})

	return "SUCCESS", nil

}
