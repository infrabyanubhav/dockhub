package models

type table struct {
	ContainerID string

	Cloneid []string
}

var TableMap map[*table]string
