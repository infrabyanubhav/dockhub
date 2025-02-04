package nodes

import (
	"context"
	"fmt"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
)

// RightNode function updates the Right node with containers matching imageID
func RightNode(cli client.Client, ctx context.Context, imageID string) []string {
	var cntlist []string
	fmt.Println("Updating right node")

	// Fetch container list
	list, err := cli.ContainerList(ctx, container.ListOptions{All: true})

	if err != nil {
		fmt.Println("Error listing containers:", err)
		return nil
	}

	// Iterate through containers and update Right node
	for _, cnt := range list {
		if cnt.Image == imageID {

			cntlist = append(cntlist, cnt.ID)
		}
	}

	return cntlist
}
