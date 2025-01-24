package services

import (
	"context"
	"fmt"

	"github.com/docker/docker/api/types"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
)

func RemoveContainer(cli *client.Client, ctx context.Context) ([]types.Container, error) {

	// Retrieve the list of containers

	cnt, err := cli.ContainerList(ctx, container.ListOptions{

		All: true,
	})
	if err != nil {
		// Return an empty slice and the error so the caller can handle it
		return nil, fmt.Errorf("error listing containers: %v", err)
	}

	// Return the containers and a nil error
	return cnt, nil
}

func GetContainer(cli *client.Client, ctx context.Context) ([]types.Container, error) {
	// Retrieve the list of containers
	cnt, err := cli.ContainerList(ctx, container.ListOptions{

		All: true,
	})
	if err != nil {
		// Return an empty slice and the error so the caller can handle it
		return nil, fmt.Errorf("error listing containers: %v", err)
	}

	// Return the containers and a nil error
	return cnt, nil
}
