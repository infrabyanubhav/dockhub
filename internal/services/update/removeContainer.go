package update

import (
	"context"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
)

func RemoveContainer(cli client.Client, ctx context.Context, cntID string) error {

	err := cli.ContainerRemove(ctx, cntID, container.RemoveOptions{

		Force: true,
	})

	if err != nil {

		return err
	}

	return nil
}
