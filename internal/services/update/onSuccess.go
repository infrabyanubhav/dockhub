package update

import (
	"automation/v/internal/utils"
	"fmt"
)

func OnSuccess() {

	fmt.Println("Containers saved successfully")

	fmt.Println("Resources getting cleaned")

	utils.ClearResources()

}
