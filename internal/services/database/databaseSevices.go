package database

import (
	"automation/v/db"
	"fmt"
)

// CheckList verifies if a given containerID exists in MongoDB
func CheckList(imagename string) bool {

	details, err := db.GetImageDetails(imagename)

	if err != nil {

		fmt.Println(err)

	}

	if details != nil {

		return true
	}

	// Construct the image name

	// Retrieve image details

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
