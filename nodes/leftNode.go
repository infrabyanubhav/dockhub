package nodes

import (
	"automation/v/db"
	"automation/v/internal/models"
	"automation/v/internal/services/update"
	"context"
	"fmt"
	"sort"

	"github.com/docker/docker/client"
)

// CreateTree fetches the latest two images and creates the nodes for them
func CreateTree(cli *client.Client, ctx context.Context, imagename *string) (models.Nodes, models.Nodes, error) {

	// Initialize node instances
	nodeInstanceLeft := models.Nodes{}

	nodeInstanceRight := models.Nodes{}

	// Get image details using the imagename
	image, err := db.GetImageDetails(*imagename)

	if err != nil {
		// Return error if image details can't be fetched
		return nodeInstanceLeft, nodeInstanceRight, fmt.Errorf("error getting image details: %v", err)
	}

	// Check if ImageIDs has at least two entries
	if len(image.ImageIDs) < 2 {

		update.UpdateContainers(*cli, ctx, image.ImageIDs[0].ImageID)

		return nodeInstanceLeft, nodeInstanceRight, fmt.Errorf("Running Container using imageID", image.ImageIDs[0].ImageID)

	}

	// Sort ImageIDs by Timestamp (assuming Timestamp is a string in RFC3339 format)
	sort.SliceStable(image.ImageIDs, func(i, j int) bool {
		// Compare the timestamps directly as strings in RFC3339 format
		return image.ImageIDs[i].AddedAt > image.ImageIDs[j].AddedAt

	})

	// Take the latest two images (after sorting by timestamp)
	latestImages := image.ImageIDs[:2]

	//left will update the node with latest image
	nodeInstanceLeft.ID = latestImages[0].ImageID

	// Process right node with the second most recent image which is running image image and have container assigned to it
	nodeInstanceRight.ID = latestImages[1].ImageID

	RightNode(*cli, ctx, latestImages[1].ImageID)

	for _, cntlist := range List {

		for _, cntinf := range cntlist.ContainerID {

			nodeInstanceRight.ContainerID = append(nodeInstanceRight.ContainerID, cntinf.id)

		}

	}

	// Return the updated nodes

	return nodeInstanceLeft, nodeInstanceRight, nil
}
