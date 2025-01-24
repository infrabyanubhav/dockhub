package services

import (
	"automation/v/internal/models"
	"context"
	"fmt"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
)

func UpdateContainers(cli *client.Client, ctx context.Context, tasklist []string) (string, error) {

	// Retrieve the list of containers

	for _, cnt := range models.Items {

		err := cli.ContainerRemove(ctx, cnt.ID, container.RemoveOptions{
			RemoveVolumes: false,

			RemoveLinks: false,

			Force: true,
		})

		if err != nil {
			// Return an empty slice and the error so the caller can handle it
			fmt.Errorf("error removing containers: %v", err)
			return "Message", err
		}

		fmt.Println("Deleting Container", cnt.Name)

		//response, err := cli.ContainerCreate(ctx, &container.Config{

		//},&container.HostConfig{

		//},&network.NetworkingConfig{},&v1.Platform{},cnt.Name)

		//if err != nil {
		//	fmt.Print(nil)
		//	return "", err
		//}

		//return response.ID, err
		//}

		// Return the containers and a nil error
		return "", nil
	}

	return "", nil
}
