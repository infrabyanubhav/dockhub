package services

import (
	"automation/v/internal/models"
	"automation/v/internal/services/nodes"
	"automation/v/internal/services/update"
	"automation/v/internal/utils"
	"context"
	"fmt"

	"github.com/docker/docker/client"
)

func Containerexec(cli *client.Client, ctx context.Context, payload *string) (string, error) {

	left, right, err := nodes.CreateTree(cli, ctx, payload)

	if err != nil {

		fmt.Println(err)
	}

	utils.CreateTask(*cli, ctx, left, right)

	for _, containerID := range models.StartTask.Q {

		err := update.RemoveContainer(*cli, ctx, containerID)

		if err != nil {

			fmt.Println(err)

		}

		message, err := update.UpdateContainers(*cli, ctx, left.ID)

		if err != nil {

			fmt.Print("Error updating container")

		}

		err = update.ConductHealthCheck(*cli, ctx, message)

		if err != nil {

			update.Rollback(*cli, ctx, message, right.ID)
		}

	}

	return "SUCCESS", nil

}
