package models

import (
	"time"
)

type Nodes struct {
	Imagename   string
	ID          string
	CreatedAt   time.Time
	ContainerID []string

	Left  *Nodes //left node will handle the running container instance
	Right *Nodes //right node will handle the  latest container instance

}
