package database

import (
	"automation/v/db"
	"fmt"

	"go.mongodb.org/mongo-driver/mongo"
)

// CheckList verifies if a given containerID exists in MongoDB
func CheckList(containerID string, imagename string) bool {

	// Construct the image name

	// Retrieve image details

	fmt.Println(imagename)
	details, err := db.GetImageDetails(imagename)
	fmt.Println(details)
	if err != nil {
		// Handle database errors
		if err == mongo.ErrNoDocuments {
			fmt.Println("No matching container found in database.")
			return false
		}
		fmt.Printf("Error retrieving image details from DB: %v\n", err)
		return false
	}

	// Ensure `details` is not nil before using it
	if details == nil {
		fmt.Println("Retrieved image details are empty.")
		return false
	}

	// Check if the container is already present
	isContainerPresent := false
	for _, existingContainer := range details.Containers {
		if existingContainer.ContainerID == containerID {
			isContainerPresent = true
			break
		}
	}

	// If the container exists, exit
	if isContainerPresent {
		fmt.Println("Container already exists, skipping update.")
		return true
	}

	// If needed, add logic to process non-existing containers
	fmt.Println("Container not found in database, proceed with necessary actions.")
	return false
}

//unc AddDatatoDB() {

//models.DB_REPO = &models.Repo{

//	FullName:    models.Task.Events[0].Project,
//	RepoName:    models.Task.Events[0].RepoName,
//	Tag:         models.Task.Events[0].Tag,
//	Project:     models.Task.Events[0].Project,
//	TriggerTime: models.Task.Events[0].TriggerTime,
//	ImageID:     models.Task.Events[0].ImageID,
//	ProjectType: models.Task.Events[0].ProjectType,
//}
//err = db.AddNewImageIDAndContainer(*payload, imageID, containerID, containerName, status, health, createdAt, ports)

//if err != nil {
//	fmt.Printf("Error saving container %s details to DB: %v\n", containerName, err)

//}
//fmt.Printf("Container %s details saved successfully for image %s.\n", containerName, fullname)
//}
