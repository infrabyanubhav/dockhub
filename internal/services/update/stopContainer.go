package update

import (
	"context"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
)

func StopContainer(cli client.Client, ctx context.Context, containerID string) error {

	err := cli.ContainerStop(ctx, containerID, container.StopOptions{})

	if err != nil {

		return err

	}

	return nil

}
