package update

import (
	"context"
	"fmt"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/docker/client"
	"github.com/docker/docker/pkg/namesgenerator"
	"github.com/docker/go-connections/nat"
	v1 "github.com/opencontainers/image-spec/specs-go/v1"
)

type containerid struct {
	id string
}

var id *containerid

func CloneContainer(cli *client.Client, ctx context.Context, imageID string) string {

	response, err := cli.ContainerCreate(ctx, &container.Config{
		Image: imageID,
	}, &container.HostConfig{
		PortBindings: map[nat.Port][]nat.PortBinding{
			"3000/tcp": {
				{HostIP: "127.0.0.1", HostPort: "3000"},
			},
		},
	}, &network.NetworkingConfig{}, v1.DescriptorEmptyJSON.Platform, namesgenerator.GetRandomName(1))

	if err != nil {
		fmt.Println(err)
		return ""
	}

	// Start the container
	if err := cli.ContainerStart(ctx, response.ID, container.StartOptions{}); err != nil {
		fmt.Println("Error starting container:", err)
		return ""
	}

	fmt.Println("Container started with ID:", response.ID)

	return response.ID
}
