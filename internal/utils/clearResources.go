package utils

import (
	"automation/v/internal/models"
)

func ClearResources() {

	models.StartTask.Q = nil

	models.Task = nil

}
