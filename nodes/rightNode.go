package nodes

import (
	"context"
	"fmt"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
)

// RightNode function updates the Right node with containers matching imageID
func RightNode(cli client.Client, ctx context.Context, imageID string) {

	// Fetch container list
	list, err := cli.ContainerList(ctx, container.ListOptions{All: true})

	if err != nil {

		fmt.Println("Error listing containers:", err)

		return
	}

	// Iterate through containers and update Right node

	cntlist := &ContainerNode{}

	inf := &ContainerInformation{}

	for _, cnt := range list {

		if cnt.ImageID == imageID {

			inf.id = cnt.ID

			cntlist.ContainerID = append(cntlist.ContainerID, *inf)

			List = append(List, *cntlist)

		}

	}

}
